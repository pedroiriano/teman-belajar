<?php
namespace local_temanbelajar\external;
use core_external\external_api;
use core_external\external_function_parameters;
use core_external\external_multiple_structure;
use core_external\external_single_structure;
use core_external\external_value;
defined('MOODLE_INTERNAL') || die();

/** Native grade report in learner view; no grade mutation or new capability. */
final class get_user_course_grades extends external_api {
    public static function execute_parameters(): external_function_parameters {
        return new external_function_parameters(['userid'=>new external_value(PARAM_INT,'Resolved learner'),
            'courseid'=>new external_value(PARAM_INT,'Enrolled visible course')]);
    }
    public static function execute(int $userid,int $courseid): array {
        global $CFG;
        $p=self::validate_parameters(self::execute_parameters(),compact('userid','courseid'));
        $system=\context_system::instance();self::validate_context($system);
        require_capability('local/temanbelajar:readanalytics',$system);
        $user=\core_user::get_user($p['userid'],'*',MUST_EXIST);\core_user::require_active_user($user);
        $course=get_course($p['courseid']);$context=\context_course::instance($course->id);
        if(!$course->visible || !is_enrolled($context,$user,'',true)){throw new \moodle_exception('nopermissions','error','','read enrolled learner grades');}
        $items=[];
        if($course->showgrades){
            require_once($CFG->libdir.'/gradelib.php');require_once($CFG->dirroot.'/grade/lib.php');
            require_once($CFG->dirroot.'/grade/report/user/lib.php');
            $gpr=new \grade_plugin_return(['type'=>'report','plugin'=>'user','courseid'=>$course->id,'userid'=>$user->id]);
            // Explicit learner visibility prevents privileged reader permissions
            // from exposing hidden totals, hidden contributions or delayed grades.
            $report=new \gradereport_user\report\user($course->id,$gpr,$context,$user->id,true);
            $report->fill_table();
            foreach($report->gradeitemsdata as $g){
                if(!empty($g['gradeishidden'])||!empty($g['gradehiddenbydate'])||!empty($g['gradeneedsupdate'])){continue;}
                $items[]=['id'=>(int)$g['id'],'itemname'=>(string)$g['itemname'],'itemtype'=>(string)$g['itemtype'],
                    'graderaw'=>isset($g['graderaw'])?(float)$g['graderaw']:null,
                    'grademin'=>(float)($g['grademin']??0),'grademax'=>(float)($g['grademax']??0),
                    'gradeformatted'=>(string)($g['gradeformatted']??''),'feedback'=>(string)($g['feedback']??''),'hidden'=>false];
            }
        }
        return ['usergrades'=>[['gradeitems'=>$items]]];
    }
    public static function execute_returns(): external_single_structure {
        return new external_single_structure(['usergrades'=>new external_multiple_structure(new external_single_structure([
            'gradeitems'=>new external_multiple_structure(new external_single_structure([
                'id'=>new external_value(PARAM_INT,'Grade item ID'),'itemname'=>new external_value(PARAM_RAW,'Item name'),
                'itemtype'=>new external_value(PARAM_ALPHA,'Moodle itemtype'),
                'graderaw'=>new external_value(PARAM_FLOAT,'Visible final raw grade',VALUE_REQUIRED,null,NULL_ALLOWED),
                'grademin'=>new external_value(PARAM_FLOAT,'Minimum'),'grademax'=>new external_value(PARAM_FLOAT,'Maximum'),
                'gradeformatted'=>new external_value(PARAM_RAW,'Formatted visible grade'),'feedback'=>new external_value(PARAM_RAW,'Visible feedback'),
                'hidden'=>new external_value(PARAM_BOOL,'Always false; hidden rows omitted'),
            ])),
        ]))]);
    }
}
