<?php
/**
 * Resume an already-issued own certificate through the existing SSO entry.
 * @package local_temanbelajar
 * @copyright 2026 Teman Belajar
 * @license http://www.gnu.org/copyleft/gpl.html GNU GPL v3 or later
 */
require_once(__DIR__ . '/../../config.php');

$issueid = required_param('id', PARAM_INT);
$url = new moodle_url('/local/temanbelajar/certificate.php', ['id' => $issueid]);
$PAGE->set_url($url);
$PAGE->set_context(context_system::instance());
$PAGE->set_cacheable(false);

if (!isloggedin() || isguestuser()) {
    // Fixed local continuation; the existing bridge owns OAuth state and sesskey.
    $SESSION->wantsurl = $url->out(false);
    redirect(new moodle_url('/local/temanbelajar/login.php'));
}

require_login(null, false, null, false);
redirect(\local_temanbelajar\local\certificate_delivery::download_url($issueid, (int)$USER->id));
