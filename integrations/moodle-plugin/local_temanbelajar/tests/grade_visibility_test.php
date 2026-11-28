<?php
namespace local_temanbelajar;
defined('MOODLE_INTERNAL') || die();

/** @covers \local_temanbelajar\external\get_user_course_grades */
final class grade_visibility_test extends \advanced_testcase {
    public function test_grade_reader_denies_guest_before_loading_learner_records(): void {
        $this->resetAfterTest();
        $this->setGuestUser();
        $this->expectException(\required_capability_exception::class);
        \local_temanbelajar\external\get_user_course_grades::execute(999999,999999);
    }
    public function test_hidden_course_grade_setting_returns_no_grades(): void {
        $this->resetAfterTest();
        $generator=$this->getDataGenerator();
        $learner=$generator->create_user();$reader=$generator->create_user();
        $course=$generator->create_course(['showgrades'=>0]);
        $generator->enrol_user($learner->id,$course->id);
        $role=$generator->create_role();
        assign_capability('local/temanbelajar:readanalytics',CAP_ALLOW,$role,\context_system::instance()->id);
        role_assign($role,$reader->id,\context_system::instance()->id);
        $this->setUser($reader);
        $result=\local_temanbelajar\external\get_user_course_grades::execute($learner->id,$course->id);
        $this->assertSame([], $result['usergrades'][0]['gradeitems']);
    }
}
