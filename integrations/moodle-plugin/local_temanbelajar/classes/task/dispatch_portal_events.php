<?php
// This file is part of Moodle - http://moodle.org/

namespace local_temanbelajar\task;

use local_temanbelajar\local\event_publisher;

defined('MOODLE_INTERNAL') || die();

/**
 * Scheduled task that retries pending Portal API learning events with exponential backoff
 * and prunes delivered outbox entries past retention.
 *
 * @package    local_temanbelajar
 * @copyright  2026 Teman Belajar
 * @license    http://www.gnu.org/copyleft/gpl.html GNU GPL v3 or later
 */
class dispatch_portal_events extends \core\task\scheduled_task {
    public function get_name(): string {
        return get_string('dispatchportalevents', 'local_temanbelajar');
    }

    public function execute(): void {
        $summary = event_publisher::dispatch_pending(50);
        if ($summary['skipped']) {
            mtrace('local_temanbelajar: portal event publisher skipped (TB_MOODLE_EVENT_INGEST_SECRET not configured)');
            return;
        }
        $purged = event_publisher::purge_delivered(event_publisher::DEFAULT_RETENTION_DAYS);
        mtrace(sprintf(
            'local_temanbelajar: dispatched=%d delivered=%d retried=%d dead_letter=%d purged=%d',
            $summary['processed'],
            $summary['delivered'],
            $summary['retried'],
            $summary['dead_letter'],
            $purged
        ));
    }
}
