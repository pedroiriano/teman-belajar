<?php
namespace local_temanbelajar\external;

use core_external\external_api;
use core_external\external_function_parameters;
use core_external\external_single_structure;
use core_external\external_value;

defined('MOODLE_INTERNAL') || die();

/** Verification is read-only and honours the issuing activity's public verification policy. */
final class verify_certificate extends external_api {
    public static function execute_parameters(): external_function_parameters {
        return new external_function_parameters(['code' => new external_value(PARAM_ALPHANUMEXT, 'Issued verification code')]);
    }

    public static function execute(string $code): array {
        global $DB;
        $params = self::validate_parameters(self::execute_parameters(), ['code' => $code]);
        $context = \context_system::instance();
        self::validate_context($context);
        require_capability('local/temanbelajar:readanalytics', $context);
        $invalid = ['valid' => false, 'message' => 'Sertifikat tidak ditemukan atau tidak tersedia untuk verifikasi publik.'];
        if (strlen($params['code']) > 64 || !\core_plugin_manager::instance()->get_plugin_info('mod_customcert')) {
            return $invalid;
        }
        // Owned by this Moodle plugin; Portal never accesses Moodle tables.
        // A possession code is not permission to disclose a private certificate.
        $records = $DB->get_records_sql("SELECT ci.id, ci.code, ci.timecreated, ci.customcertid,
                u.firstname, u.lastname, u.firstnamephonetic, u.lastnamephonetic, u.middlename, u.alternatename,
                c.name AS certificatename, c.course, co.fullname AS coursename
            FROM {customcert_issues} ci
            JOIN {customcert} c ON c.id = ci.customcertid
            JOIN {course} co ON co.id = c.course
            JOIN {user} u ON u.id = ci.userid
            WHERE ci.code = :code AND c.verifyany = 1 AND u.deleted = 0", ['code' => $params['code']], 0, 2);
        if (count($records) !== 1) {
            return $invalid;
        }
        $issue = reset($records);
        if (class_exists('\\customcertelement_expiry\\element') &&
                \customcertelement_expiry\element::has_expiry($issue->customcertid)) {
            // Do not assert validity for an expiry-aware certificate without the
            // native verifier evaluating that extension's rules.
            return $invalid;
        }
        $cm = get_coursemodule_from_instance('customcert', $issue->customcertid, $issue->course, false, MUST_EXIST);
        $url = new \moodle_url('/mod/customcert/verify_certificate.php', [
            'contextid' => \context_module::instance($cm->id)->id, 'code' => $issue->code,
        ]);
        return ['valid' => true, 'code' => $issue->code, 'recipient_name' => fullname($issue),
            'course_name' => $issue->coursename, 'certificate_name' => $issue->certificatename,
            'issued_at' => (int)$issue->timecreated, 'verification_url' => $url->out(false)];
    }

    public static function execute_returns(): external_single_structure {
        return new external_single_structure([
            'valid' => new external_value(PARAM_BOOL, 'Issuer confirms certificate validity'),
            'message' => new external_value(PARAM_TEXT, 'Verification unavailable or invalid', VALUE_OPTIONAL),
            'code' => new external_value(PARAM_ALPHANUMEXT, 'Verification code', VALUE_OPTIONAL),
            'recipient_name' => new external_value(PARAM_TEXT, 'Recipient display name', VALUE_OPTIONAL),
            'course_name' => new external_value(PARAM_TEXT, 'Course name', VALUE_OPTIONAL),
            'certificate_name' => new external_value(PARAM_TEXT, 'Certificate title', VALUE_OPTIONAL),
            'issued_at' => new external_value(PARAM_INT, 'Issue timestamp', VALUE_OPTIONAL),
            'verification_url' => new external_value(PARAM_URL, 'Native Moodle verification page', VALUE_OPTIONAL),
        ]);
    }
}
