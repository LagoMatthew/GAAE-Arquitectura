import csv,sys,time,json,urllib.request,base64
run,queue=sys.argv[1:3]
start=time.monotonic()
def get(url,auth=False):
    headers={"Authorization":"Basic "+base64.b64encode(b"lab:labpass").decode()} if auth else {}
    with urllib.request.urlopen(urllib.request.Request(url,headers=headers),timeout=2) as r:return json.load(r)
with open("results/"+run+"-series.csv","w",newline="") as out:
    w=csv.writer(out);w.writerow(["seconds","legacy_attempts","breaker_short","accepted","completed","queue_messages"]);out.flush()
    while True:
        try:
            a=get("http://localhost:8080/lab/results")
            q=get("http://localhost:15672/api/queues/%2F/scholarships",True).get("messages","") if queue=="1" else ""
            w.writerow([round(time.monotonic()-start,2),a["legacy_attempts"],a["breaker_short"],a["scholarships_accepted"],a["scholarships_completed"],q]);out.flush()
        except (OSError,ValueError,KeyError):pass
        time.sleep(2)
