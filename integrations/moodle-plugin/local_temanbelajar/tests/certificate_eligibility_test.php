<?php
namespace local_temanbelajar;
defined('MOODLE_INTERNAL') || die();

/** @covers ::local_temanbelajar_after_require_login */
final class certificate_eligibility_test extends \advanced_testcase {
    public function test_guard_requires_formal_completion_and_preserves_unrelated_modules(): void {
        global $CFG;
        require_once($CFG->dirroot.'/local/temanbelajar/lib.php');
        $this->resetAfterTest();
        $course=$this->getDataGenerator()->create_course(['enablecompletion'=>1]);
        $user=$this->getDataGenerator()->create_user();
        $this->getDataGenerator()->enrol_user($user->id,$course->id);
        $page=$this->getDataGenerator()->create_module('page',['course'=>$course->id]);
        $this->setUser($user);
        \local_temanbelajar_after_require_login($course,false,(object)['modname'=>'page','id'=>$page->cmid],false,false);
        set_config('formal_certificate_modules',(string)$page->cmid,'local_temanbelajar');
        // The callback's semantic gate is independent of the certificate issuer;
        // use the existing course module context without creating a real issue.
        $this->expectException(\moodle_exception::class);
        \local_temanbelajar_after_require_login($course,false,(object)['modname'=>'customcert','id'=>$page->cmid,'course'=>$course->id],false,false);
    }
}
