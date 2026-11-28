<?php
// This file is part of Moodle - http://moodle.org/

namespace local_temanbelajar;

use local_temanbelajar\local\event_publisher;

defined('MOODLE_INTERNAL') || die();

/**
 * Isolated observer for Moodle formal learning events published to Portal API Event Inbox.
 *
 * Intentionally separated from \local_temanbelajar\observer (which owns SSO/SLO identity
 * callbacks under AGENTS.md §2A). All handlers are fail-safe so a Portal API outage never
 * interrupts Moodle enrolment, activity completion, grading, or course administration.
 *
 * @package    local_temanbelajar
 * @copyright  2026 Teman Belajar
 * @license    http://www.gnu.org/copyleft/gpl.html GNU GPL v3 or later
 */
final class learning_event_observer {
    /**
     * Handle \core\event\user_enrolment_created -> learning.user_enrolled.
     */
    public static function user_enrolment_created(\core\event\user_enrolment_created $event): void {
        try {
            $userid = (int) $event->relateduserid;
            $courseid = (int) $event->courseid;
            if ($userid <= 0 || $courseid <= 0) {
                return;
            }
            $eventid = sprintf('moodle-enrol-%d-%d-%d', $courseid, $userid, (int) $event->objectid);
            $envelope = event_publisher::build_envelope(
                $eventid,
                'learning.user_enrolled',
                event_publisher::resolve_subject_id($userid),
                [
                    'moodle_user_id' => $userid,
                    'moodle_course_id' => $courseid,
                    'enrolment_id' => (int) $event->objectid,
                    'enrol_method' => (string) ($event->other['enrol'] ?? ''),
                ],
                (int) $event->timecreated
            );
            event_publisher::enqueue($envelope, true);
        } catch (\Throwable $e) {
            debugging('local_temanbelajar event enqueue skipped (user_enrolment_created): ' . $e->getMessage(), DEBUG_DEVELOPER);
        }
    }

    /**
     * Handle \core\event\course_completed -> learning.course_completed.
     */
    public static function course_completed(\core\event\course_completed $event): void {
        try {
            $userid = (int) $event->relateduserid;
            $courseid = (int) $event->courseid;
            if ($userid <= 0 || $courseid <= 0) {
                return;
            }
            $eventid = sprintf('moodle-course-complete-%d-%d-%d', $courseid, $userid, (int) $event->timecreated);
            $envelope = event_publisher::build_envelope(
                $eventid,
                'learning.course_completed',
                event_publisher::resolve_subject_id($userid),
                [
                    'moodle_user_id' => $userid,
                    'moodle_course_id' => $courseid,
                    'completion_id' => (int) $event->objectid,
                    'completed_at' => gmdate('Y-m-d\TH:i:s\Z', (int) $event->timecreated),
                ],
                (int) $event->timecreated
            );
            event_publisher::enqueue($envelope, true);
        } catch (\Throwable $e) {
            debugging('local_temanbelajar event enqueue skipped (course_completed): ' . $e->getMessage(), DEBUG_DEVELOPER);
        }
    }

    /**
     * Handle \core\event\course_module_completion_updated -> learning.activity_completed.
     */
    public static function course_module_completion_updated(\core\event\course_module_completion_updated $event): void {
        try {
            $userid = (int) $event->relateduserid;
            $courseid = (int) $event->courseid;
            $cmid = (int) $event->contextinstanceid;
            $state = (int) ($event->other['completionstate'] ?? 0);
            // Publish only completed / completed-pass states (Moodle COMPLETION_COMPLETE=1, COMPLETION_COMPLETE_PASS=2).
            if ($userid <= 0 || $courseid <= 0 || !in_array($state, [1, 2], true)) {
                return;
            }
            $eventid = sprintf('moodle-activity-complete-%d-%d-%d-%d', $courseid, $cmid, $userid, $state);
            $envelope = event_publisher::build_envelope(
                $eventid,
                'learning.activity_completed',
                event_publisher::resolve_subject_id($userid),
                [
                    'moodle_user_id' => $userid,
                    'moodle_course_id' => $courseid,
                    'cmid' => $cmid,
                    'completion_state' => $state,
                ],
                (int) $event->timecreated
            );
            event_publisher::enqueue($envelope, true);
        } catch (\Throwable $e) {
            debugging('local_temanbelajar event enqueue skipped (course_module_completion_updated): ' . $e->getMessage(), DEBUG_DEVELOPER);
        }
    }

    /**
     * Handle \core\event\badge_awarded -> learning.badge_awarded.
     */
    public static function badge_awarded(\core\event\badge_awarded $event): void {
        try {
            $userid = (int) $event->relateduserid;
            $badgeid = (int) $event->objectid;
            if ($userid <= 0 || $badgeid <= 0) {
                return;
            }
            $eventid = sprintf('moodle-badge-%d-%d-%d', $badgeid, $userid, (int) $event->timecreated);
            $envelope = event_publisher::build_envelope(
                $eventid,
                'learning.badge_awarded',
                event_publisher::resolve_subject_id($userid),
                [
                    'moodle_user_id' => $userid,
                    'moodle_course_id' => (int) $event->courseid,
                    'badge_id' => $badgeid,
                    'badge_issued_id' => (int) ($event->other['badgeissuedid'] ?? 0),
                ],
                (int) $event->timecreated
            );
            event_publisher::enqueue($envelope, true);
        } catch (\Throwable $e) {
            debugging('local_temanbelajar event enqueue skipped (badge_awarded): ' . $e->getMessage(), DEBUG_DEVELOPER);
        }
    }

    /**
     * Handle \core\event\course_updated -> learning.course_updated.
     */
    public static function course_updated(\core\event\course_updated $event): void {
        try {
            $courseid = (int) $event->courseid;
            if ($courseid <= 1) {
                return;
            }
            $eventid = sprintf('moodle-course-updated-%d-%d', $courseid, (int) $event->timecreated);
            $envelope = event_publisher::build_envelope(
                $eventid,
                'learning.course_updated',
                'moodle-course:' . $courseid,
                [
                    'moodle_course_id' => $courseid,
                    'fullname' => (string) ($event->other['fullname'] ?? ''),
                    'shortname' => (string) ($event->other['shortname'] ?? ''),
                ],
                (int) $event->timecreated
            );
            event_publisher::enqueue($envelope, true);
        } catch (\Throwable $e) {
            debugging('local_temanbelajar event enqueue skipped (course_updated): ' . $e->getMessage(), DEBUG_DEVELOPER);
        }
    }
}
