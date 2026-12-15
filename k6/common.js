import http from 'k6/http';
import { sleep, check } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import exec from 'k6/execution';
export const base='http://localhost:8080';
export const run=__ENV.RUN_ID||'manual';
const peak=Number(__ENV.VUS||80);
export const stages=[{duration:'10s',target:Math.max(1,Math.floor(peak/4))},{duration:'20s',target:peak},{duration:'30s',target:peak},{duration:'5s',target:0}];
export const healthError=new Rate('health_error');
export const healthTime=new Trend('health_time',true);
export const statusError=new Rate('status_error');
export const statusRecovery=new Rate('status_recovery_error');
export const scholarshipAccepted=new Counter('scholarship_accepted');
export const healthCreated=new Counter('health_created');
export const healthConflict=new Counter('health_conflict');
export const unique=()=>run+'-'+exec.vu.idInTest+'-'+exec.scenario.iterationInTest;
export function status(){
 const r=http.get(base+'/api/tramites?id=E'+(exec.vu.idInTest%12),{tags:{flow:'status'}});
 statusError.add(r.status!==200);
 if(exec.instance.currentTestRunDuration>55000)statusRecovery.add(r.status!==200);
 check(r,{'status 200':x=>x.status===200});sleep(.1);
}
export function scholarship(){
 const r=http.post(base+'/api/becas',JSON.stringify({id:unique(),document:'S'.repeat(4096)}),{headers:{'Content-Type':'application/json'},tags:{flow:'scholarship'}});
 if([201,202].includes(r.status))scholarshipAccepted.add(1);
 check(r,{'accepted':x=>[201,202].includes(x.status)});sleep(.1);
}
export function health(){
 const r=http.post(base+'/api/citas',JSON.stringify({slot:run+'-slot-'+(exec.scenario.iterationInTest%300),student:unique()}),{headers:{'Content-Type':'application/json'},tags:{flow:'health'},responseCallback:http.expectedStatuses(201,409)});
 healthError.add(![201,409].includes(r.status));healthTime.add(r.timings.duration);
 if(r.status===201)healthCreated.add(1);if(r.status===409)healthConflict.add(1);
 check(r,{'reserved or conflict':x=>[201,409].includes(x.status)});sleep(.1);
}
export function summary(data){return {['results/'+run+'.json']:JSON.stringify(data,null,2),stdout:JSON.stringify({run,metrics:data.metrics},null,2)+'\n'};}
