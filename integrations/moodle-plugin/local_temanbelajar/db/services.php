<?php
/**
 * Web service definitions for local_temanbelajar.
 *
 * @package    local_temanbelajar
 * @copyright  2026 Teman Belajar
 * @license    http://www.gnu.org/copyleft/gpl.html GNU GPL v3 or later
 */

$functions = array(
    'local_temanbelajar_get_user_course_grades' => array(
        'classname' => 'local_temanbelajar\external\get_user_course_grades',
        'methodname' => 'execute', 'description' => 'Reads native learner-visible grades for an enrolled course.',
        'type' => 'read', 'ajax' => false, 'capabilities' => 'local/temanbelajar:readanalytics',
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_revoke_user_sessions' => array(
        'classname' => 'local_temanbelajar\\external\\revoke_user_sessions',
        'methodname' => 'execute', 'description' => 'Revokes sessions of an explicitly linked central identity.',
        'type' => 'write', 'ajax' => false, 'capabilities' => 'local/temanbelajar:revokesessions',
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_get_user_courses' => array(
        'classname' => 'local_temanbelajar\external\get_user_courses',
        'methodname' => 'execute',
        'description' => 'Reads active learner enrolments and Moodle-owned progress for the restricted integration service.',
        'type' => 'read',
        'ajax' => false,
        'capabilities' => 'local/temanbelajar:readanalytics',
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_resolve_federated_user' => array(
        'classname'   => 'local_temanbelajar\external\resolve_federated_user',
        'methodname'  => 'execute',
        'classpath'   => 'local/temanbelajar/classes/external/resolve_federated_user.php',
        'description' => 'Resolves a federated user to a local Moodle user by OIDC subject.',
        'type'        => 'read',
        'ajax'        => true,
        'services'    => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_get_learning_analytics' => array(
        'classname'   => 'local_temanbelajar\external\get_learning_analytics',
        'methodname'  => 'execute',
        'classpath'   => 'local/temanbelajar/classes/external/get_learning_analytics.php',
        'description' => 'Gets privacy-safe learning analytics for an inclusive date range.',
        'type'        => 'read',
        'ajax'        => true,
        'services'    => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_list_visible_courses' => array(
        'classname' => 'local_temanbelajar\external\list_visible_courses',
        'methodname' => 'execute',
        'description' => 'Lists visible Moodle courses through a least-privilege allowlisted contract.',
        'type' => 'read',
        'ajax' => false,
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_list_webinars' => array(
        'classname' => 'local_temanbelajar\external\list_webinars',
        'methodname' => 'execute',
        'description' => 'Lists learner-visible Moodle mod_zoom webinars using an allowlisted contract.',
        'type' => 'read',
        'ajax' => false,
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_get_webinar' => array(
        'classname' => 'local_temanbelajar\external\get_webinar',
        'methodname' => 'execute',
        'description' => 'Gets one learner-visible Moodle mod_zoom webinar.',
        'type' => 'read',
        'ajax' => false,
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_register_webinar' => array(
        'classname' => 'local_temanbelajar\external\register_webinar',
        'methodname' => 'execute',
        'description' => 'Atomically registers a learner for a Moodle mod_zoom webinar.',
        'type' => 'write',
        'ajax' => false,
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_cancel_webinar' => array(
        'classname' => 'local_temanbelajar\external\cancel_webinar',
        'methodname' => 'execute',
        'description' => 'Cancels a learner webinar registration before the session starts.',
        'type' => 'write',
        'ajax' => false,
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_get_user_certificates' => array(
        'classname' => 'local_temanbelajar\external\get_user_certificates',
        'methodname' => 'execute',
        'classpath' => 'local/temanbelajar/classes/external/get_user_certificates.php',
        'description' => 'Gets user certificates issued by mod_customcert.',
        'type' => 'read',
        'ajax' => false,
        'services' => array('teman_belajar_integration'),
    ),
    'local_temanbelajar_verify_certificate' => array(
        'classname' => 'local_temanbelajar\external\verify_certificate',
        'methodname' => 'execute',
        'description' => 'Verifies an issued certificate only when Moodle permits public verification.',
        'type' => 'read',
        'ajax' => false,
        'services' => array('teman_belajar_integration'),
    ),
);

$services = array(
    'Teman Belajar Integration' => array(
        'functions' => array(
            'local_temanbelajar_revoke_user_sessions',
            'local_temanbelajar_get_user_courses',
            'local_temanbelajar_list_visible_courses',
            'core_enrol_get_users_courses',
            'core_completion_get_course_completion_status',
            'gradereport_user_get_grade_items',
            'local_temanbelajar_get_user_course_grades',
            'local_temanbelajar_resolve_federated_user',
            'local_temanbelajar_get_learning_analytics',
            'local_temanbelajar_list_webinars',
            'local_temanbelajar_get_webinar',
            'local_temanbelajar_register_webinar',
            'local_temanbelajar_cancel_webinar',
            'local_temanbelajar_get_user_certificates',
            'local_temanbelajar_verify_certificate',
            'enrol_manual_enrol_users',
        ),
        'restrictedusers' => 1,
        'enabled' => 1,
        'shortname' => 'teman_belajar_integration'
    )
);


