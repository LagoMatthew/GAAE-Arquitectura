import csv,json,pathlib,statistics
root=pathlib.Path('results')
rows=[]
for p in sorted(root.glob('*-before.json')):
    run=p.name.removesuffix('-before.json')
    summary=root/(run+'.json');after=root/(run+'-after.json')
    if not summary.exists() or not after.exists(): continue
    b=json.loads(p.read_text());a=json.loads(after.read_text())
    m=json.loads(summary.read_text()).get('metrics',{})
    def val(k,v):return m.get(k,{}).get('values',{}).get(v,'')
    drain=root/(run+'-drained.json');d=json.loads(drain.read_text()) if drain.exists() else a
    series=root/(run+'-series.csv');qs=[];duration=''
    if series.exists():
        with series.open() as src:
            samples=list(csv.DictReader(src))
        qs=[int(x['queue_messages']) for x in samples if x['queue_messages'].isdigit()]
        if samples:duration=samples[-1]['seconds']
    rows.append([run,val('http_req_duration','p(95)'),val('http_req_failed','rate'),val('http_reqs','rate'),val('health_time','p(95)'),val('health_error','rate'),val('status_error','rate'),val('status_recovery_error','rate'),a['cache_hits']-b['cache_hits'],a['cache_misses']-b['cache_misses'],a['legacy_attempts']-b['legacy_attempts'],a['breaker_short']-b['breaker_short'],a['scholarships_accepted']-b['scholarships_accepted'],d['scholarships_completed']-b['scholarships_completed'],max(qs) if qs else '',duration,val('health_created','count'),val('health_conflict','count'),(root/(run+'-exit.txt')).read_text().strip()])
cols=['run','p95_ms','error_rate','req_s','health_p95_ms','health_error_rate','status_error_rate','recovery_error_rate','cache_hits','cache_misses','legacy_attempts','breaker_short','accepted','completed_after_drain','max_queue_sample','last_sample_seconds','health_created','health_conflict','k6_exit']
with (root/'registro.csv').open('w',newline='') as out:
    w=csv.writer(out);w.writerow(cols);w.writerows(rows)
with (root/'medianas.csv').open('w',newline='') as out:
    w=csv.writer(out);w.writerow(['experiment_variant','metric','n','median','min','max'])
    for group in sorted(set(r[0].rsplit('-',1)[0] for r in rows)):
        group_rows=[r for r in rows if r[0].rsplit('-',1)[0]==group]
        for i,c in enumerate(cols[1:-1],1):
            nums=[float(r[i]) for r in group_rows if r[i]!='']
            if nums:w.writerow([group,c,len(nums),statistics.median(nums),min(nums),max(nums)])
print(f'{len(rows)} ejecuciones registradas. Revisar umbrales, registros y series antes de aceptar ADR.')
