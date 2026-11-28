<?php
namespace local_temanbelajar\local;
defined('MOODLE_INTERNAL') || die();

/** Own issued PDFs only; native mod_customcert retains generation and privacy. */
final class certificate_delivery {
    public static function download_url(int $issueid, int $userid): \moodle_url {
        global $DB;
        if ($issueid <= 0 || $userid <= 0) {
            throw new \moodle_exception('invalidcertificate', 'local_temanbelajar');
        }
        $issue = $DB->get_record('customcert_issues', ['id' => $issueid, 'userid' => $userid],
            'id, customcertid', IGNORE_MISSING);
        if (!$issue) {
            throw new \moodle_exception('invalidcertificate', 'local_temanbelajar');
        }
        return new \moodle_url('/mod/customcert/my_certificates.php', [
            'userid' => $userid,
            'certificateid' => (int)$issue->customcertid,
            'downloadcert' => 1,
        ]);
    }
}
