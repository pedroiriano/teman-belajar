<?php
// This file is part of Moodle - http://moodle.org/

defined('MOODLE_INTERNAL') || die();

function xmldb_local_temanbelajar_upgrade($oldversion) {
    global $DB;

    if ($oldversion < 2026082002) {
        $service = $DB->get_record('external_services', [
            'shortname' => 'teman_belajar_integration',
        ]);
        if ($service) {
            if (!empty($service->component) && $service->component !== 'local_temanbelajar') {
                throw new moodle_exception('Existing Teman Belajar service is owned by another component');
            }
            $service->name = 'Teman Belajar Integration';
            $service->component = 'local_temanbelajar';
            $DB->update_record('external_services', $service);
        }

        upgrade_plugin_savepoint(true, 2026082002, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082003) {
        // Refresh event observers so federated identities can never inherit
        // Moodle Site Administrator from an existing linked login.
        upgrade_plugin_savepoint(true, 2026082003, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082004) {
        // Records the governed cross-origin front-channel cookie
        // reconciliation behavior in federated_logout.php.
        upgrade_plugin_savepoint(true, 2026082004, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082005) {
        // Records recovery-administrator identity reconciliation and cleanup
        // of prohibited OAuth2 links to Site Administrator accounts.
        upgrade_plugin_savepoint(true, 2026082005, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082006) {
        // Records exact recovery-username reconciliation and OAuth2 link
        // cleanup using Moodle user objects rather than array keys.
        upgrade_plugin_savepoint(true, 2026082006, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082007) {
        // Records idempotent recreation of a missing configured local recovery
        // account before the Site Administrator boundary is reconciled.
        upgrade_plugin_savepoint(true, 2026082007, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082008) {
        // Records fail-closed federated login handling for system-level
        // Manager drift in addition to the Site Administrator boundary.
        upgrade_plugin_savepoint(true, 2026082008, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082009) {
        // Records the explicit username-plus-LMS-Administrator entitlement for
        // the single approved federated Moodle Site Administrator.
        upgrade_plugin_savepoint(true, 2026082009, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082010) {
        // Records the signed top-level logout bridge used when browsers block
        // Moodle's third-party front-channel session cookie.
        upgrade_plugin_savepoint(true, 2026082010, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082011) {
        // Moodle-initiated logout now uses signed top-level Portal and Admin
        // hops. No persistent schema or capability change is required.
        upgrade_plugin_savepoint(true, 2026082011, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082700) {
        $dbman = $DB->get_manager();

        $policy = new xmldb_table('local_tb_webinar_policy');
        $policy->add_field('id', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL, XMLDB_SEQUENCE);
        $policy->add_field('cmid', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL);
        $policy->add_field('capacity', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL, null, '0');
        $policy->add_field('timecreated', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL);
        $policy->add_field('timemodified', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL);
        $policy->add_key('primary', XMLDB_KEY_PRIMARY, ['id']);
        $policy->add_key('cmid_fk', XMLDB_KEY_FOREIGN_UNIQUE, ['cmid'], 'course_modules', ['id']);
        if (!$dbman->table_exists($policy)) {
            $dbman->create_table($policy);
        }

        $registration = new xmldb_table('local_tb_webinar_reg');
        $registration->add_field('id', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL, XMLDB_SEQUENCE);
        $registration->add_field('cmid', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL);
        $registration->add_field('userid', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL);
        $registration->add_field('status', XMLDB_TYPE_CHAR, '10', null, XMLDB_NOTNULL, null, 'registered');
        $registration->add_field('idempotencykey', XMLDB_TYPE_CHAR, '64', null, XMLDB_NOTNULL);
        $registration->add_field('timecreated', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL);
        $registration->add_field('timemodified', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL);
        $registration->add_key('primary', XMLDB_KEY_PRIMARY, ['id']);
        $registration->add_key('cmid_fk', XMLDB_KEY_FOREIGN, ['cmid'], 'course_modules', ['id']);
        $registration->add_key('userid_fk', XMLDB_KEY_FOREIGN, ['userid'], 'user', ['id']);
        $registration->add_key('cmid_user_unique', XMLDB_KEY_UNIQUE, ['cmid', 'userid']);
        $registration->add_key('idempotency_unique', XMLDB_KEY_UNIQUE, ['idempotencykey']);
        $registration->add_index('cmid_status_idx', XMLDB_INDEX_NOTUNIQUE, ['cmid', 'status']);
        $registration->add_index('userid_status_idx', XMLDB_INDEX_NOTUNIQUE, ['userid', 'status']);
        if (!$dbman->table_exists($registration)) {
            $dbman->create_table($registration);
        }

        upgrade_plugin_savepoint(true, 2026082700, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026082701) {
        $dbman = $DB->get_manager();
        $operations = new xmldb_table('local_tb_webinar_ops');
        $operations->add_field('id', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL, XMLDB_SEQUENCE);
        $operations->add_field('cmid', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL);
        $operations->add_field('userid', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL);
        $operations->add_field('operation', XMLDB_TYPE_CHAR, '10', null, XMLDB_NOTNULL);
        $operations->add_field('idempotencykey', XMLDB_TYPE_CHAR, '64', null, XMLDB_NOTNULL);
        $operations->add_field('timecreated', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL);
        $operations->add_key('primary', XMLDB_KEY_PRIMARY, ['id']);
        $operations->add_key('cmid_fk', XMLDB_KEY_FOREIGN, ['cmid'], 'course_modules', ['id']);
        $operations->add_key('userid_fk', XMLDB_KEY_FOREIGN, ['userid'], 'user', ['id']);
        $operations->add_key('idempotency_unique', XMLDB_KEY_UNIQUE, ['idempotencykey']);
        $operations->add_index('user_cmid_time_idx', XMLDB_INDEX_NOTUNIQUE, ['userid', 'cmid', 'timecreated']);
        if (!$dbman->table_exists($operations)) {
            $dbman->create_table($operations);
        }

        upgrade_plugin_savepoint(true, 2026082701, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026083100) {
        // Refresh external-service definitions for the least-privilege visible
        // course catalogue. No schema or capability change is required.
        upgrade_plugin_savepoint(true, 2026083100, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026091400) {
        // Refresh external-service definitions for mod_customcert integration.
        // No schema change required.
        upgrade_plugin_savepoint(true, 2026091400, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026091401) {
        // Broaden federated user identity resolution with username/email fallback.
        // No schema change required.
        upgrade_plugin_savepoint(true, 2026091401, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026091503) {
        // Ensure webservice integration role has manual enrol capabilities and role allow assign
        $role = $DB->get_record('role', ['shortname' => 'integrationapi']);
        if ($role) {
            $syscontext = context_system::instance();
            assign_capability('enrol/manual:enrol', CAP_ALLOW, $role->id, $syscontext->id, true);
            assign_capability('moodle/course:view', CAP_ALLOW, $role->id, $syscontext->id, true);
            assign_capability('moodle/role:assign', CAP_ALLOW, $role->id, $syscontext->id, true);

            $studentRole = $DB->get_record('role', ['shortname' => 'student']);
            if ($studentRole && !$DB->record_exists('role_allow_assign', ['roleid' => $role->id, 'allowassign' => $studentRole->id])) {
                $DB->insert_record('role_allow_assign', (object)[
                    'roleid' => $role->id,
                    'allowassign' => $studentRole->id,
                ]);
            }
        }

        upgrade_plugin_savepoint(true, 2026091503, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026101300) {
        // Register the read-only learning progress contract; no schema or role change.
        upgrade_plugin_savepoint(true, 2026101300, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026101700) {
        // Register read-only certificate verification; no schema or role changes.
        upgrade_plugin_savepoint(true, 2026101700, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026101900) {
        // Additive transcript read fields and configured certificate eligibility callback.
        // No role, identity, grade or participant schema change.
        upgrade_plugin_savepoint(true, 2026101900, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026101901) {
        // Register read-only learner-view grade report; no role/capability grants.
        upgrade_plugin_savepoint(true, 2026101901, 'local', 'temanbelajar');
    }

    if ($oldversion < 2026112800) {
        $dbman = $DB->get_manager();
        $outbox = new xmldb_table('local_tb_event_outbox');
        $outbox->add_field('id', XMLDB_TYPE_INTEGER, '10', null, XMLDB_NOTNULL, XMLDB_SEQUENCE);
        $outbox->add_field('eventid', XMLDB_TYPE_CHAR, '128', null, XMLDB_NOTNULL);
        $outbox->add_field('eventtype', XMLDB_TYPE_CHAR, '128', null, XMLDB_NOTNULL);
        $outbox->add_field('subjectid', XMLDB_TYPE_CHAR, '128', null, XMLDB_NOTNULL);
        $outbox->add_field('payload', XMLDB_TYPE_TEXT, null, null, XMLDB_NOTNULL);
        $outbox->add_field('status', XMLDB_TYPE_CHAR, '20', null, XMLDB_NOTNULL, null, 'pending');
        $outbox->add_field('attempts', XMLDB_TYPE_INTEGER, '4', null, XMLDB_NOTNULL, null, '0');
        $outbox->add_field('nextattemptat', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL, null, '0');
        $outbox->add_field('lasterror', XMLDB_TYPE_CHAR, '255', null, null);
        $outbox->add_field('timecreated', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL);
        $outbox->add_field('timemodified', XMLDB_TYPE_INTEGER, '12', null, XMLDB_NOTNULL);
        $outbox->add_field('deliveredat', XMLDB_TYPE_INTEGER, '12', null, null);
        $outbox->add_key('primary', XMLDB_KEY_PRIMARY, ['id']);
        $outbox->add_key('eventid_unique', XMLDB_KEY_UNIQUE, ['eventid']);
        $outbox->add_index('status_next_idx', XMLDB_INDEX_NOTUNIQUE, ['status', 'nextattemptat']);
        $outbox->add_index('status_delivered_idx', XMLDB_INDEX_NOTUNIQUE, ['status', 'deliveredat']);
        if (!$dbman->table_exists($outbox)) {
            $dbman->create_table($outbox);
        }

        upgrade_plugin_savepoint(true, 2026112800, 'local', 'temanbelajar');
    }
    return true;
}

