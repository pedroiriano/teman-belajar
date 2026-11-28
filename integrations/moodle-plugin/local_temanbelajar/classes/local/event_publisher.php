<?php
// This file is part of Moodle - http://moodle.org/

namespace local_temanbelajar\local;

defined('MOODLE_INTERNAL') || die();

/**
 * Signed HMAC-SHA256 Event Outbox and Publisher from Moodle to Portal API Event Inbox (TASK-011 / D-012-10).
 *
 * Persists canonical EventEnvelopes idempotently in {local_tb_event_outbox} so Moodle user actions
 * never fail during Portal API outages, then delivers signed webhooks with bounded exponential backoff.
 *
 * @package    local_temanbelajar
 * @copyright  2026 Teman Belajar
 * @license    http://www.gnu.org/copyleft/gpl.html GNU GPL v3 or later
 */
final class event_publisher {
    public const OUTBOX_TABLE = 'local_tb_event_outbox';
    public const SOURCE_NAME = 'moodle:local_temanbelajar';
    public const SCHEMA_VERSION = '1.0';
    public const MAX_ATTEMPTS = 5;
    public const DEFAULT_RETENTION_DAYS = 14;

    public const STATUS_PENDING = 'pending';
    public const STATUS_DELIVERED = 'delivered';
    public const STATUS_DEAD_LETTER = 'dead_letter';

    /** @var string[] Canonical event types accepted by Portal API */
    public const SUPPORTED_EVENT_TYPES = [
        'learning.user_enrolled',
        'learning.course_completed',
        'learning.activity_completed',
        'learning.badge_awarded',
        'learning.certificate_issued',
        'learning.course_updated',
    ];

    /** @var callable|null Optional HTTP transport override for unit tests. */
    private static $transportoverride = null;

    /**
     * Override HTTP transport in automated tests.
     * Signature: fn(string $url, string $body, array $headers): array{status:int, error:string}
     *
     * @param callable|null $transport
     */
    public static function set_transport_for_tests(?callable $transport): void {
        self::$transportoverride = $transport;
    }

    /**
     * Resolve internal Portal API event ingest URL from environment.
     */
    public static function ingest_url(): string {
        $url = trim((string) getenv('PORTAL_EVENT_INGEST_URL'));
        if ($url === '') {
            $url = 'http://api:8080/api/v1/internal/moodle/events';
        }
        if (!preg_match('#^https?://#i', $url)) {
            return '';
        }
        return $url;
    }

    /**
     * Resolve shared HMAC ingest secret from environment (never stored in Moodle DB or logged).
     */
    public static function ingest_secret(): string {
        $secret = trim((string) getenv('TB_MOODLE_EVENT_INGEST_SECRET'));
        if ($secret === '' || str_starts_with($secret, 'CHANGE_ME')) {
            return '';
        }
        return $secret;
    }

    /**
     * Whether signed event publishing is configured.
     */
    public static function is_configured(): bool {
        return self::ingest_url() !== '' && self::ingest_secret() !== '';
    }

    /**
     * Compute canonical lowercase hex HMAC-SHA256 signature matching Portal API HMACAuthMiddleware:
     * HMAC-SHA256(timestamp + "\n" + body, secret).
     */
    public static function compute_signature(int $timestamp, string $body, string $secret): string {
        return hash_hmac('sha256', $timestamp . "\n" . $body, $secret);
    }

    /**
     * Exponential retry backoff in seconds (30s, 60s, 120s, 240s, 600s).
     */
    public static function backoff_seconds(int $attempts): int {
        $schedule = [1 => 30, 2 => 60, 3 => 120, 4 => 240, 5 => 600];
        return $schedule[$attempts] ?? 600;
    }

    /**
     * Build a canonical EventEnvelope strictly matching Portal API's DisallowUnknownFields() JSON contract.
     *
     * @param string $eventid Unique idempotency identifier (<= 128 chars).
     * @param string $eventtype One of SUPPORTED_EVENT_TYPES.
     * @param string $subjectid Stable learner or resource subject identifier (<= 128 chars).
     * @param array<string,mixed> $payload Structured event details object.
     * @param int|null $occurredat Unix timestamp (UTC); defaults to current time.
     * @return array<string,mixed>
     */
    public static function build_envelope(
        string $eventid,
        string $eventtype,
        string $subjectid,
        array $payload,
        ?int $occurredat = null
    ): array {
        $eventid = substr(trim($eventid), 0, 128);
        $eventtype = trim($eventtype);
        $subjectid = substr(trim($subjectid), 0, 128);
        if ($eventid === '' || !in_array($eventtype, self::SUPPORTED_EVENT_TYPES, true) || $subjectid === '') {
            throw new \coding_exception('Invalid Teman Belajar event envelope fields');
        }
        $ts = $occurredat !== null && $occurredat > 0 ? $occurredat : time();
        $iso = gmdate('Y-m-d\TH:i:s\Z', $ts);

        return [
            'event_id' => $eventid,
            'event_type' => $eventtype,
            'occurred_at' => $iso,
            'source' => self::SOURCE_NAME,
            'subject_id' => $subjectid,
            'payload' => (object) $payload,
            'schema_version' => self::SCHEMA_VERSION,
        ];
    }

    /**
     * Resolve a stable non-PII subject identifier for a Moodle user.
     * Prefers federated OAuth2 username/idnumber when present, falling back to moodle-user:<id>.
     */
    public static function resolve_subject_id(int $userid): string {
        global $DB;
        if ($userid <= 0) {
            return 'moodle-system';
        }
        try {
            $linked = $DB->get_record('auth_oauth2_linked_login', ['userid' => $userid], 'id, username', IGNORE_MULTIPLE);
            if ($linked && trim((string) $linked->username) !== '') {
                return substr(trim((string) $linked->username), 0, 128);
            }
            $user = $DB->get_record('user', ['id' => $userid], 'id, idnumber, username', IGNORE_MISSING);
            if ($user) {
                if (trim((string) $user->idnumber) !== '') {
                    return substr(trim((string) $user->idnumber), 0, 128);
                }
                if (trim((string) $user->username) !== '') {
                    return substr(trim((string) $user->username), 0, 128);
                }
            }
        } catch (\Throwable $e) {
            // Fall through to deterministic numeric fallback; never break Moodle learning actions.
        }
        return 'moodle-user:' . $userid;
    }

    /**
     * Persist an envelope idempotently into {local_tb_event_outbox} and optionally attempt immediate delivery.
     *
     * @param array<string,mixed> $envelope
     * @param bool $tryimmediate Attempt one fast best-effort HTTP delivery immediately.
     * @return int|null Outbox row ID if persisted or already present.
     */
    public static function enqueue(array $envelope, bool $tryimmediate = true): ?int {
        global $DB;

        $json = json_encode($envelope, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
        if ($json === false) {
            return null;
        }

        $eventid = (string) ($envelope['event_id'] ?? '');
        $eventtype = (string) ($envelope['event_type'] ?? '');
        $subjectid = (string) ($envelope['subject_id'] ?? '');
        $now = time();

        $existing = $DB->get_record(self::OUTBOX_TABLE, ['eventid' => $eventid], 'id', IGNORE_MISSING);
        if ($existing) {
            return (int) $existing->id;
        }

        $record = (object) [
            'eventid' => $eventid,
            'eventtype' => $eventtype,
            'subjectid' => $subjectid,
            'payload' => $json,
            'status' => self::STATUS_PENDING,
            'attempts' => 0,
            'nextattemptat' => $now,
            'lasterror' => null,
            'timecreated' => $now,
            'timemodified' => $now,
            'deliveredat' => null,
        ];

        $id = (int) $DB->insert_record(self::OUTBOX_TABLE, $record);
        $record->id = $id;

        if ($tryimmediate && (self::$transportoverride !== null || self::is_configured())) {
            self::deliver_record($record, $now);
        }

        return $id;
    }

    /**
     * Dispatch pending outbox events that are due for delivery or retry.
     *
     * @param int $limit Maximum rows to process per scheduled run.
     * @param int|null $now Optional clock override for deterministic tests.
     * @return array{processed:int, delivered:int, retried:int, dead_letter:int, skipped:bool}
     */
    public static function dispatch_pending(int $limit = 50, ?int $now = null): array {
        global $DB;

        $summary = [
            'processed' => 0,
            'delivered' => 0,
            'retried' => 0,
            'dead_letter' => 0,
            'skipped' => false,
        ];

        if (self::$transportoverride === null && !self::is_configured()) {
            $summary['skipped'] = true;
            return $summary;
        }

        $clock = $now ?? time();
        $rows = $DB->get_records_select(
            self::OUTBOX_TABLE,
            'status = :status AND nextattemptat <= :now',
            ['status' => self::STATUS_PENDING, 'now' => $clock],
            'nextattemptat ASC, id ASC',
            '*',
            0,
            max(1, min($limit, 200))
        );

        foreach ($rows as $row) {
            $outcome = self::deliver_record($row, $clock);
            $summary['processed']++;
            if ($outcome === self::STATUS_DELIVERED) {
                $summary['delivered']++;
            } else if ($outcome === self::STATUS_DEAD_LETTER) {
                $summary['dead_letter']++;
            } else {
                $summary['retried']++;
            }
        }

        return $summary;
    }

    /**
     * Delete delivered outbox rows older than retention days.
     */
    public static function purge_delivered(int $retentiondays = self::DEFAULT_RETENTION_DAYS, ?int $now = null): int {
        global $DB;
        $days = max(1, $retentiondays);
        $cutoff = ($now ?? time()) - ($days * 86400);
        $count = $DB->count_records_select(
            self::OUTBOX_TABLE,
            'status = :status AND deliveredat IS NOT NULL AND deliveredat < :cutoff',
            ['status' => self::STATUS_DELIVERED, 'cutoff' => $cutoff]
        );
        if ($count > 0) {
            $DB->delete_records_select(
                self::OUTBOX_TABLE,
                'status = :status AND deliveredat IS NOT NULL AND deliveredat < :cutoff',
                ['status' => self::STATUS_DELIVERED, 'cutoff' => $cutoff]
            );
        }
        return (int) $count;
    }

    /**
     * Deliver one outbox row with HMAC-SHA256 signing and update its persistent status.
     */
    private static function deliver_record(\stdClass $row, int $now): string {
        global $DB;

        $url = self::ingest_url();
        $secret = self::ingest_secret();
        if (self::$transportoverride !== null && $secret === '') {
            $secret = 'test-secret-only';
        }
        if ($url === '' || $secret === '') {
            return self::STATUS_PENDING;
        }

        $body = (string) $row->payload;
        $signature = self::compute_signature($now, $body, $secret);
        $headers = [
            'Content-Type: application/json',
            'Accept: application/json',
            'X-TB-Timestamp: ' . $now,
            'X-TB-Signature: ' . $signature,
        ];

        $result = self::post_json($url, $body, $headers);
        $statuscode = (int) ($result['status'] ?? 0);
        $errortext = trim((string) ($result['error'] ?? ''));

        $attempts = ((int) $row->attempts) + 1;

        if ($statuscode === 202 || $statuscode === 200) {
            $DB->update_record(self::OUTBOX_TABLE, (object) [
                'id' => $row->id,
                'status' => self::STATUS_DELIVERED,
                'attempts' => $attempts,
                'lasterror' => null,
                'timemodified' => $now,
                'deliveredat' => $now,
            ]);
            return self::STATUS_DELIVERED;
        }

        // Non-retryable contract errors (400/409/413/415/422) move directly to dead_letter.
        $nonretryable = in_array($statuscode, [400, 409, 413, 415, 422], true);
        $sanitizederror = $statuscode > 0
            ? 'http_' . $statuscode
            : ('transport_' . substr(preg_replace('/[^a-zA-Z0-9_:-]+/', '_', $errortext ?: 'error'), 0, 120));

        if ($nonretryable || $attempts >= self::MAX_ATTEMPTS) {
            $DB->update_record(self::OUTBOX_TABLE, (object) [
                'id' => $row->id,
                'status' => self::STATUS_DEAD_LETTER,
                'attempts' => $attempts,
                'lasterror' => substr($sanitizederror, 0, 255),
                'timemodified' => $now,
            ]);
            return self::STATUS_DEAD_LETTER;
        }

        $DB->update_record(self::OUTBOX_TABLE, (object) [
            'id' => $row->id,
            'status' => self::STATUS_PENDING,
            'attempts' => $attempts,
            'nextattemptat' => $now + self::backoff_seconds($attempts),
            'lasterror' => substr($sanitizederror, 0, 255),
            'timemodified' => $now,
        ]);
        return self::STATUS_PENDING;
    }

    /**
     * Perform a bounded internal HTTP POST without ever logging secrets or headers.
     *
     * @param string $url
     * @param string $body
     * @param string[] $headers
     * @return array{status:int, error:string}
     */
    private static function post_json(string $url, string $body, array $headers): array {
        if (self::$transportoverride !== null) {
            $fn = self::$transportoverride;
            return $fn($url, $body, $headers);
        }

        if (!function_exists('curl_init')) {
            return ['status' => 0, 'error' => 'curl_unavailable'];
        }

        $ch = curl_init($url);
        if ($ch === false) {
            return ['status' => 0, 'error' => 'curl_init_failed'];
        }

        curl_setopt_array($ch, [
            CURLOPT_POST => true,
            CURLOPT_POSTFIELDS => $body,
            CURLOPT_HTTPHEADER => $headers,
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_CONNECTTIMEOUT => 2,
            CURLOPT_TIMEOUT => 4,
            CURLOPT_FOLLOWLOCATION => false,
            CURLOPT_MAXREDIRS => 0,
        ]);

        curl_exec($ch);
        $httpcode = (int) curl_getinfo($ch, CURLINFO_HTTP_CODE);
        $curlerrno = curl_errno($ch);
        $curlerror = $curlerrno !== 0 ? ('errno_' . $curlerrno) : '';
        curl_close($ch);

        return ['status' => $httpcode, 'error' => $curlerror];
    }
}
