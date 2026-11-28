<?php
namespace local_temanbelajar;
defined('MOODLE_INTERNAL') || die();

/** @covers \local_temanbelajar\external\get_user_courses */
final class get_user_courses_test extends \advanced_testcase {
    public function test_unprivileged_caller_cannot_read_another_learner(): void {
        $this->resetAfterTest();
        $user = $this->getDataGenerator()->create_user();
        $this->setUser($user);
        $this->expectException(\required_capability_exception::class);
        \local_temanbelajar\external\get_user_courses::execute($user->id);
    }

    public function test_activity_progress_is_live_and_distinct_from_formal_completion(): void {
        global $CFG;
        $this->resetAfterTest();
        require_once($CFG->libdir . '/completionlib.php');
        $generator = $this->getDataGenerator();
        $learner = $generator->create_user();
        $reader = $generator->create_user();
        $roleid = $generator->create_role();
        assign_capability('local/temanbelajar:readanalytics', CAP_ALLOW, $roleid, \context_system::instance()->id);
        role_assign($roleid, $reader->id, \context_system::instance()->id);
        $course = $generator->create_course(['enablecompletion' => 1]);
        $hidden = $generator->create_course(['visible' => 0]);
        $disabled = $generator->create_course(['enablecompletion' => 0]);
        foreach ([$course, $hidden, $disabled] as $c) {
            $generator->enrol_user($learner->id, $c->id);
        }
        $page = $generator->create_module('page', ['course' => $course->id, 'completion' => COMPLETION_TRACKING_MANUAL]);
        $this->setUser($reader);
        $read = fn() => array_column(\local_temanbelajar\external\get_user_courses::execute($learner->id), null, 'id');
        $result = $read();
        $this->assertArrayNotHasKey($hidden->id, $result);
        $this->assertNull($result[$disabled->id]['progress']);
        $this->assertSame('unavailable', $result[$disabled->id]['completion_status']);
        $this->assertEquals(0, $result[$course->id]['progress']);
        $completion = new \completion_info($course);
        $cm = get_coursemodule_from_id('page', $page->cmid);
        $completion->update_state($cm, COMPLETION_COMPLETE, $learner->id);
        $result = $read();
        $this->assertEquals(100, $result[$course->id]['progress']);
        $this->assertFalse($result[$course->id]['completed']);
        $this->assertSame('unavailable', $result[$course->id]['completion_status']);
        // Changing only the reader context must never change learner progress.
        $this->setUser($learner);
        $learnercontext = new \local_temanbelajar\learning\learner_completion($course, (int)$learner->id);
        $this->assertEquals($learnercontext->percentage(), $result[$course->id]['progress']);
    }
}
