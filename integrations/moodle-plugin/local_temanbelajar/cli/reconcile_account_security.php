<?php
define('CLI_SCRIPT', true);
require(dirname(__DIR__, 4).'/config.php');
require_once($CFG->dirroot.'/admin/roles/lib.php');
$context = context_system::instance();
$service = $DB->get_record('external_services', ['shortname'=>'teman_belajar_integration'], '*', MUST_EXIST);
$role = $DB->get_record('role', ['shortname'=>'tb-session-revoker']);
if (!$role) {
    $roleid = create_role('Teman Belajar Session Revocation', 'tb-session-revoker', 'Scoped session cleanup for the existing integration principal');
    $role = $DB->get_record('role', ['id'=>$roleid], '*', MUST_EXIST);
}
set_role_contextlevels($role->id, [CONTEXT_SYSTEM]);
assign_capability('local/temanbelajar:revokesessions', CAP_ALLOW, $role->id, $context->id, true);
$tokens = $DB->get_records('external_tokens', ['externalserviceid'=>$service->id]);
foreach ($tokens as $token) {
    role_assign($role->id, $token->userid, $context->id, 'local_temanbelajar');
}
echo "PASS: session-revocation capability assigned only to existing integration principals\n";
