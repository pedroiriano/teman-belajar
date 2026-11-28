<?php
namespace local_temanbelajar;
defined('MOODLE_INTERNAL') || die();

/** @covers \local_temanbelajar\local\certificate_delivery */
final class certificate_delivery_test extends \advanced_testcase {
    public function test_only_owner_can_download_an_existing_issue(): void {
        global $DB;
        $this->resetAfterTest();
        $user = $this->getDataGenerator()->create_user();
        $other = $this->getDataGenerator()->create_user();
        $course = $this->getDataGenerator()->create_course();
        $cert = $this->getDataGenerator()->create_module('customcert', ['course' => $course->id]);
        $issueid = $DB->insert_record('customcert_issues', (object)[
            'userid' => $user->id, 'customcertid' => $cert->id, 'code' => 'testissue01',
            'timecreated' => time(),
        ]);
        $url = \local_temanbelajar\local\certificate_delivery::download_url($issueid, $user->id);
        $this->assertEquals($cert->id, $url->get_param('certificateid'));
        $this->assertEquals($user->id, $url->get_param('userid'));
        $this->assertEquals(1, $url->get_param('downloadcert'));
        foreach ([[$issueid, $other->id], [2147483647, $user->id], [0, $user->id], [$issueid, 0]] as [$id, $uid]) {
            try {
                \local_temanbelajar\local\certificate_delivery::download_url($id, $uid);
                $this->fail('Unavailable or foreign issue accepted');
            } catch (\moodle_exception $e) {
                $this->assertSame('invalidcertificate', $e->errorcode);
            }
        }
        $this->assertEquals(1, $DB->count_records('customcert_issues'));
    }
}
