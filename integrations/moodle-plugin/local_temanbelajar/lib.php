<?php
defined('MOODLE_INTERNAL') || die();

/** Content eligibility only: this callback does not change login or identity. */
function local_temanbelajar_after_require_login($courseorid, $autologinguest, $cm, $setwantsurltome, $preventredirect) {
    global $CFG, $USER;
    if (!$cm || $cm->modname !== 'customcert') {
        return;
    }
    $guarded = array_filter(array_map('intval', explode(',', (string)get_config('local_temanbelajar', 'formal_certificate_modules'))));
    if (!in_array((int)$cm->id, $guarded, true)) {
        return;
    }
    // Keep the native management preview. Requesting one's own issued PDF still
    // requires formal completion, including when the caller is an administrator.
    if (has_capability('mod/customcert:manage', context_module::instance($cm->id)) &&
            !optional_param('downloadown', false, PARAM_BOOL)) {
        return;
    }
    require_once($CFG->libdir . '/completionlib.php');
    $completion = new completion_info(get_course($cm->course));
    if (!$completion->is_course_complete($USER->id)) {
        throw new moodle_exception('certificatecompletionrequired', 'local_temanbelajar',
            new moodle_url('/course/view.php', ['id' => $cm->course]));
    }
}
