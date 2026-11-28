<?php
namespace local_temanbelajar\external;

use context_system;
use core_external\external_api;
use core_external\external_function_parameters;
use core_external\external_multiple_structure;
use core_external\external_single_structure;
use core_external\external_value;

defined('MOODLE_INTERNAL') || die();

/** Read model for the restricted integration service, never a completion engine. */
final class get_user_courses extends external_api {
    public static function execute_parameters(): external_function_parameters {
        return new external_function_parameters([
            'userid' => new external_value(PARAM_INT, 'Resolved Moodle learner ID'),
        ]);
    }

    public static function execute(int $userid): array {
        global $CFG;
        require_once($CFG->libdir . '/enrollib.php');
        require_once($CFG->libdir . '/completionlib.php');
        $params = self::validate_parameters(self::execute_parameters(), ['userid' => $userid]);
        $context = context_system::instance();
        self::validate_context($context);
        require_capability('local/temanbelajar:readanalytics', $context);
        $user = \core_user::get_user($params['userid'], '*', MUST_EXIST);
        \core_user::require_active_user($user);
        $access = get_complete_user_data('id', $user->id)->lastcourseaccess ?? [];

        $result = [];
        // Active enrolments only; Moodle owns access and all learning state.
        foreach (enrol_get_users_courses($user->id, true, 'id,shortname,fullname,category,visible,enablecompletion,showgrades') as $course) {
            if ((int)$course->id === SITEID || empty($course->visible)) {
                continue;
            }
            $category = \core_course_category::get($course->category, IGNORE_MISSING, true);
            if (!$category || !$category->visible) {
                continue;
            }
            $completion = new \local_temanbelajar\learning\learner_completion($course, (int)$user->id);
            $record = new \completion_completion(['course' => $course->id, 'userid' => $user->id]);
            $result[] = [
                'id' => (int)$course->id,
                'shortname' => $course->shortname,
                'fullname' => $course->fullname,
                'lastaccess' => (int)($access[$course->id] ?? 0),
                'completed_at' => $record->timecompleted ? (int)$record->timecompleted : null,
                'grades_visible' => (bool)$course->showgrades,
                'progress' => $completion->percentage(),
                // 100% activities does not imply that formal course criteria passed.
                'completed' => $completion->is_course_complete($user->id),
                'completion_status' => $completion->is_course_complete($user->id) ? 'completed' :
                    ($completion->is_enabled() && $completion->has_criteria() ? 'incomplete' : 'unavailable'),
            ];
        }
        return $result;
    }

    public static function execute_returns(): external_multiple_structure {
        return new external_multiple_structure(new external_single_structure([
            'id' => new external_value(PARAM_INT, 'Course ID'),
            'shortname' => new external_value(PARAM_TEXT, 'Course short name'),
            'fullname' => new external_value(PARAM_TEXT, 'Course full name'),
            'lastaccess' => new external_value(PARAM_INT, 'Last course access timestamp'),
            'completed_at' => new external_value(PARAM_INT, 'Formal completion timestamp from Moodle', VALUE_REQUIRED, null, NULL_ALLOWED),
            'grades_visible' => new external_value(PARAM_BOOL, 'Course allows learners to see grades'),
            'progress' => new external_value(PARAM_FLOAT, 'Activity completion percent; null when unavailable', VALUE_REQUIRED, null, NULL_ALLOWED),
            'completed' => new external_value(PARAM_BOOL, 'Formal Moodle course completion'),
            'completion_status' => new external_value(PARAM_ALPHA, 'completed, incomplete, or unavailable when no formal criteria are configured'),
        ]));
    }
}
