<?php
namespace local_temanbelajar\external;
use core_external\external_api;
use core_external\external_function_parameters;
use core_external\external_value;
use core_external\external_single_structure;
defined('MOODLE_INTERNAL') || die();

class revoke_user_sessions extends external_api {
    public static function execute_parameters() {
        return new external_function_parameters([
            'subject' => new external_value(PARAM_RAW_TRIMMED, 'Validated central identity subject'),
            'username' => new external_value(PARAM_RAW_TRIMMED, 'Central identity username'),
        ]);
    }
    public static function execute(string $subject, string $username): array {
        global $DB, $CFG;
        $params = self::validate_parameters(self::execute_parameters(), compact('subject', 'username'));
        $context = \context_system::instance();
        self::validate_context($context);
        require_capability('local/temanbelajar:revokesessions', $context);
        if (!preg_match('/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/D', $params['subject']) || strlen($params['username']) > 255) {
            throw new \invalid_parameter_exception('Invalid federated identity');
        }
        $issuer = rtrim((string)($CFG->local_temanbelajar_keycloakissuer ?? ''), '/');
        if ($issuer === '') { throw new \moodle_exception('invalidparameter', 'error'); }
        // Only explicitly linked identities from the governed issuer. No email/native-user fallback.
        $users = $DB->get_records_sql('SELECT DISTINCT u.id FROM {user} u
            JOIN {auth_oauth2_linked_login} l ON l.userid=u.id
            JOIN {oauth2_issuer} i ON i.id=l.issuerid
            WHERE u.deleted=0 AND (l.username=:subject OR l.username=:username)
              AND (i.baseurl=:issuer OR i.baseurl=:issuertrail)', [
                'subject'=>$params['subject'], 'username'=>$params['username'],
                'issuer'=>$issuer, 'issuertrail'=>$issuer.'/',
            ]);
        if (count($users) > 1) { throw new \moodle_exception('invalidparameter', 'error'); }
        foreach ($users as $user) { \core\session\manager::kill_user_sessions((int)$user->id); }
        return ['revoked'=>true, 'mapped'=>count($users) === 1];
    }
    public static function execute_returns() {
        return new external_single_structure([
            'revoked'=>new external_value(PARAM_BOOL, 'Session cleanup completed'),
            'mapped'=>new external_value(PARAM_BOOL, 'Federated learner was mapped'),
        ]);
    }
}
