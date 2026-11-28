<?php
// This file is part of Moodle - http://moodle.org/

/**
 * Event observers for local_temanbelajar.
 *
 * @package    local_temanbelajar
 * @copyright  2026 Teman Belajar
 * @license    http://www.gnu.org/copyleft/gpl.html GNU GPL v3 or later
 */

defined('MOODLE_INTERNAL') || die();

$observers = [
    [
        'eventname' => '\\core\\event\\user_loggedin',
        'callback' => '\\local_temanbelajar\\observer::user_loggedin',
        'priority' => 1000,
    ],
    [
        'eventname' => '\\core\\event\\user_loggedout',
        'callback' => '\\local_temanbelajar\\observer::user_loggedout',
        'priority' => 1000,
    ],
    [
        'eventname' => '\\core\\event\\user_enrolment_created',
        'callback' => '\\local_temanbelajar\\learning_event_observer::user_enrolment_created',
        'priority' => 200,
    ],
    [
        'eventname' => '\\core\\event\\course_completed',
        'callback' => '\\local_temanbelajar\\learning_event_observer::course_completed',
        'priority' => 200,
    ],
    [
        'eventname' => '\\core\\event\\course_module_completion_updated',
        'callback' => '\\local_temanbelajar\\learning_event_observer::course_module_completion_updated',
        'priority' => 200,
    ],
    [
        'eventname' => '\\core\\event\\badge_awarded',
        'callback' => '\\local_temanbelajar\\learning_event_observer::badge_awarded',
        'priority' => 200,
    ],
    [
        'eventname' => '\\core\\event\\course_updated',
        'callback' => '\\local_temanbelajar\\learning_event_observer::course_updated',
        'priority' => 200,
    ],
];
