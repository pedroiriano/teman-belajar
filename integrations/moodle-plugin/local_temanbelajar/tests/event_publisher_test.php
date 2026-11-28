<?php
// This file is part of Moodle - http://moodle.org/

namespace local_temanbelajar;

use local_temanbelajar\local\event_publisher;

/**
 * Unit tests for signed HMAC-SHA256 Moodle Event Outbox & Publisher (TASK-011 / D-012-10).
 *
 * @package    local_temanbelajar
 * @copyright  2026 Teman Belajar
 * @license    http://www.gnu.org/copyleft/gpl.html GNU GPL v3 or later
 * @covers     \local_temanbelajar\local\event_publisher
 */
final class event_publisher_test extends \advanced_testcase {
    protected function tearDown(): void {
        event_publisher::set_transport_for_tests(null);
        parent::tearDown();
    }

    public function test_hmac_signature_matches_portal_api_contract(): void {
        $ts = 1795860000;
        $body = '{"event_id":"evt-1","event_type":"learning.course_completed"}';
        $secret = 'super-secret-ingest-key';

        $expected = hash_hmac('sha256', $ts . "\n" . $body, $secret);
        $this->assertSame($expected, event_publisher::compute_signature($ts, $body, $secret));
    }

    public function test_build_envelope_contains_exact_canonical_keys(): void {
        $env = event_publisher::build_envelope(
            'moodle-course-complete-10-42-1795860000',
            'learning.course_completed',
            'learner-subject-1',
            ['moodle_course_id' => 10, 'moodle_user_id' => 42],
            1795860000
        );

        $this->assertSame([
            'event_id',
            'event_type',
            'occurred_at',
            'source',
            'subject_id',
            'payload',
            'schema_version',
        ], array_keys($env));
        $this->assertSame('moodle:local_temanbelajar', $env['source']);
        $this->assertSame('1.0', $env['schema_version']);
        $this->assertSame('2026-11-28T10:00:00Z', $env['occurred_at']);
    }

    public function test_enqueue_delivers_and_is_idempotent(): void {
        global $DB;
        $this->resetAfterTest();

        $captured = [];
        event_publisher::set_transport_for_tests(static function (string $url, string $body, array $headers) use (&$captured): array {
            $captured[] = ['url' => $url, 'body' => $body, 'headers' => $headers];
            return ['status' => 202, 'error' => ''];
        });

        $env = event_publisher::build_envelope(
            'moodle-enrol-5-9-100',
            'learning.user_enrolled',
            'asn-demo',
            ['moodle_course_id' => 5, 'moodle_user_id' => 9],
            1795860000
        );

        $id1 = event_publisher::enqueue($env, true);
        $id2 = event_publisher::enqueue($env, true);

        $this->assertSame($id1, $id2);
        $this->assertCount(1, $captured);
        $row = $DB->get_record(event_publisher::OUTBOX_TABLE, ['id' => $id1], '*', MUST_EXIST);
        $this->assertSame(event_publisher::STATUS_DELIVERED, $row->status);
        $this->assertSame(1, (int) $row->attempts);
    }

    public function test_retry_backoff_and_dead_letter_after_max_attempts(): void {
        global $DB;
        $this->resetAfterTest();

        event_publisher::set_transport_for_tests(static fn(): array => ['status' => 503, 'error' => 'unavailable']);

        $env = event_publisher::build_envelope(
            'moodle-retry-1',
            'learning.activity_completed',
            'asn-retry',
            ['cmid' => 77],
            1795860000
        );

        $id = event_publisher::enqueue($env, false);
        $clock = time() + 10;

        for ($i = 1; $i < event_publisher::MAX_ATTEMPTS; $i++) {
            $res = event_publisher::dispatch_pending(10, $clock);
            $this->assertSame(1, $res['retried']);
            $row = $DB->get_record(event_publisher::OUTBOX_TABLE, ['id' => $id], '*', MUST_EXIST);
            $this->assertSame(event_publisher::STATUS_PENDING, $row->status);
            $clock = ((int) $row->nextattemptat) + 1;
        }

        $final = event_publisher::dispatch_pending(10, $clock);
        $this->assertSame(1, $final['dead_letter']);
        $row = $DB->get_record(event_publisher::OUTBOX_TABLE, ['id' => $id], '*', MUST_EXIST);
        $this->assertSame(event_publisher::STATUS_DEAD_LETTER, $row->status);
        $this->assertSame('http_503', $row->lasterror);
    }

    public function test_conflict_409_moves_immediately_to_dead_letter(): void {
        global $DB;
        $this->resetAfterTest();

        event_publisher::set_transport_for_tests(static fn(): array => ['status' => 409, 'error' => 'collision']);

        $env = event_publisher::build_envelope(
            'moodle-conflict-1',
            'learning.course_updated',
            'moodle-course:12',
            ['moodle_course_id' => 12],
            1795860000
        );

        $id = event_publisher::enqueue($env, true);
        $row = $DB->get_record(event_publisher::OUTBOX_TABLE, ['id' => $id], '*', MUST_EXIST);
        $this->assertSame(event_publisher::STATUS_DEAD_LETTER, $row->status);
        $this->assertSame(1, (int) $row->attempts);
    }
}
