<?php
namespace local_temanbelajar\learning;

defined('MOODLE_INTERNAL') || die();

/** Read completion through Moodle APIs using the learner's module visibility. */
final class learner_completion extends \completion_info {
    private \stdClass $sourcecourse;
    private int $learnerid;

    public function __construct(\stdClass $course, int $userid) {
        parent::__construct($course);
        $this->sourcecourse = $course;
        $this->learnerid = $userid;
    }

    public function get_activities() {
        // Core completion_info::get_activities() implicitly uses the current
        // integration caller. Its visibility can differ from the learner's.
        $result = [];
        foreach (get_fast_modinfo($this->sourcecourse, $this->learnerid)->get_cms() as $cm) {
            if ($cm->completion != COMPLETION_TRACKING_NONE && !$cm->deletioninprogress) {
                $result[$cm->id] = $cm;
            }
        }
        return $result;
    }

    public function percentage(): ?float {
        if (!$this->is_enabled() || !$this->is_tracked_user($this->learnerid)) {
            return null;
        }
        if ($this->is_course_complete($this->learnerid)) {
            return 100.0;
        }
        $modules = $this->get_user_activities_with_completion($this->learnerid);
        if (!$modules) {
            return null;
        }
        return $this->count_modules_completed($this->learnerid, array_keys($modules)) / count($modules) * 100;
    }
}
