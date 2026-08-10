# -*- coding: utf-8 -*-
"""RM2-08H offline-DK NEGATIVE / attack-surface driver (final-closure negatives)."""
import hashlib, json, os, sys, time, urllib.request, urllib.error, base64
BASE = os.environ.get("AEGIS_OFFLINE_DK_BASE", sys.argv[1] if len(sys.argv)>1 else "http://127.0.0.1:8001")
USER = os.environ.get("AEGIS_OTA_USER","admin")
DB_HOST=os.environ.get("AEGIS_SUPPLIER_DB_HOST","127.0.0.1"); DB_PORT=int(os.environ.get("AEGIS_SUPPLIER_DB_PORT","3307"))
DB_USER=os.environ.get("AEGIS_SUPPLIER_DB_USER","aegisdrive_app"); DB_PWD=os.environ.get("AEGIS_SUPPLIER_DB_PWD","aegisdrive_local_dev_password"); DB_NAME=os.environ.get("AEGIS_SUPPLIER_DB_NAME","aegisdrive")
PASS=FAIL=0
def ok(label,cond,extra="",hard=False):
    global PASS,FAIL
    if cond: PASS+=1; print("  [PASS] %s %s"%(label,extra))
    else: FAIL+=1; print("  [FAIL] %s %s"%(label,extra))
def req(method,url,payload=None,token=None,timeout=40):
    data=json.dumps(payload).encode() if payload is not None else None
    h={"Content-Type":"application/json"}
    if token: h["Authorization"]="Bearer "+token
    r=urllib.request.Request(url,data=data,headers=h,method=method)
    try:
        with urllib.request.urlopen(r,timeout=timeout) as x: return x.status,json.loads(x.read())
    except urllib.error.HTTPError as e:
        try: return e.code,json.loads(e.read().decode())
        except Exception: return e.code,{}
def penv(key):
    p=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..","configs","env","platform.local.env")
    for line in open(p,encoding="utf-8"):
        line=line.strip()
        if line.startswith("#") or "=" not in line: continue
        k,_,v=line.partition("=")
        if k.strip()==key: return v.strip()
    return ""
def login():
    pwd=os.environ.get("AEGIS_OTA_PWD") or penv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD") or "Rm2!0y7dFeulcj5E#2026"
    st,res=req("POST",BASE+"/api/v1/auth/login",{"username":USER,"password":pwd})
    d=res.get("data") or {}
    return d.get("access_token") or d.get("token")
def db():
    import pymysql
    return pymysql.connect(host=DB_HOST,port=DB_PORT,user=DB_USER,password=DB_PWD,database=DB_NAME)
def rfc3339_plus(secs):
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(time.time()+secs))
try:
    import ecdsa as _E; _H=True
except Exception:
    try:
        from cryptography.hazmat.primitives.asymmetric import ec,utils
        from cryptography.hazmat.primitives import hashes,serialization
        _H=False
    except Exception: _H=None
def gen_device_key():
    if _H:
        sk=_E.SigningKey.generate(curve=_E.NIST256p); return sk,sk.get_verifying_key().to_string()
    sk=ec.generate_private_key(ec.SECP256R1()); pub=sk.public_key().public_numbers()
    return sk,(b"\\x04"+pub.x.to_bytes(32,"big")+pub.y.to_bytes(32,"big"))
def pubkey_pem(priv):
    if _H: return priv.get_verifying_key().to_pem().decode("ascii")
    return priv.public_key().public_bytes(encoding=serialization.Encoding.PEM,format=serialization.PublicFormat.SubjectPublicKeyInfo).decode("ascii")
def _low_s_der(priv,canonical):
    n=0xFFFFFFFF00000000FFFFFFFFFFFFFFFFBCE6FAADA7179E84F3B9CAC2FC632551; half=n>>1
    if _H:
        sig=priv.sign(canonical,sigencode=_E.util.sigencode_der); r,s=_E.util.sigdecode_der(sig,priv.curve.order)
    else:
        sig=priv.sign(canonical,ec.ECDSA(hashes.SHA256())); r,s=utils.decode_dss_signature(sig)
    if s>half: s=n-s
    def intb(v):
        b=v.to_bytes((v.bit_length()+7)//8 or 1,"big")
        return b"\\x00"+b if b[0]>=0x80 else b
    rb,sb=intb(r),intb(s)
    return b"\\x30"+bytes([2+len(rb)+2+len(sb)])+b"\\x02"+bytes([len(rb)])+rb+b"\\x02"+bytes([len(sb)])+sb
def device_receipt_receipt_id(dev):
    pre={"receipt_id":"DV-0000000000000000","device_id":dev["device_id"],"lease_id":dev["lease_id"],"vehicle_id":dev["vehicle_id"],"gateway_id":dev["gateway_id"],"action":dev["action"],"sequence_no":dev["sequence_no"],"counter":dev["counter"],"status":dev["status"],"verified_at_unix":dev["verified_at_unix"]}
    d=hashlib.sha256(json.dumps(pre,separators=(",",":"),sort_keys=False).encode()).hexdigest()
    return "DV-"+d[:16]
def canonical_device_json(dev):
    obj={"receipt_id":dev["receipt_id"],"device_id":dev["device_id"],"lease_id":dev["lease_id"],"vehicle_id":dev["vehicle_id"],"gateway_id":dev["gateway_id"],"action":dev["action"],"sequence_no":dev["sequence_no"],"counter":dev["counter"],"status":dev["status"],"verified_at_unix":dev["verified_at_unix"]}
    return json.dumps(obj,separators=(",",":"),sort_keys=False)
def gateway_receipt(gw_req):
    canon=("AEGIS-GATEWAY-RECEIPT\\n"+gw_req["gateway_id"]+"\\x1f"+gw_req["lease_id"]+"\\x1f"+gw_req["device_id"]+"\\x1f"+gw_req["vehicle_id"]+"\\x1f"+gw_req["action"]+"\\x1f"+str(gw_req["sequence_no"])+"\\x1f"+str(gw_req["counter"])+"\\x1f"+gw_req["status"]+"\\x1f"+str(gw_req["verified_at_unix"]))
    d=hashlib.sha256(canon.encode()).hexdigest()
    return {"receipt_id":"GA-"+d[:16],"gateway_id":gw_req["gateway_id"],"lease_id":gw_req["lease_id"],"device_id":gw_req["device_id"],"vehicle_id":gw_req["vehicle_id"],"action":gw_req["action"],"sequence_no":gw_req["sequence_no"],"counter":gw_req["counter"],"allow":(gw_req["status"]=="ALLOW"),"status":gw_req["status"],"verified_at_unix":gw_req["verified_at_unix"],"receipt_digest":d}
def mint_device_receipt(priv,dev):
    dev["receipt_id"]=device_receipt_receipt_id(dev)
    der=_low_s_der(priv,canonical_device_json(dev).encode())
    return dict(dev,signature_hex=der.hex())
def main():
    global PASS,FAIL
    if _H is None: print("[ABORT] need ecdsa or cryptography"); sys.exit(2)
    tok=login()
    if not tok: print("[ABORT] login failed"); sys.exit(2)
    conn=db(); cur=conn.cursor(); suffix=time.strftime("%H%M%S")
    print("== RM2-08H offline DK NEGATIVE (run %s) == base=%s"%(suffix,BASE))
    dev_priv,_=gen_device_key(); dev_id="NDK-"+suffix; veh_id="NVEH-"+suffix; gw_id="NGW-"+suffix; lease_id="NL-"+suffix
    ckpt=hashlib.sha256(("neg-dk-"+suffix).encode()).hexdigest()
    cur.execute("INSERT INTO key_state_checkpoints (checkpoint_id,subject_id,aid,sequence_number,event_digest,current_control_key_hash,state_digest,status) VALUES (UNHEX(%s),%s,'AID',1,'0xe','0xk','0xs','FINALIZED') ON DUPLICATE KEY UPDATE status='FINALIZED'",(ckpt,"SUB"+suffix))
    cur.execute("INSERT INTO gateway_identities (gateway_id,public_key_pem,key_algorithm,key_status,status) VALUES (%s,%s,'ECDSA_P256','ACTIVE','ACTIVE') ON DUPLICATE KEY UPDATE public_key_pem=VALUES(public_key_pem),key_status='ACTIVE',status='ACTIVE'",(dev_id,pubkey_pem(dev_priv)))
    conn.commit()
    st,res=req("POST",BASE+"/api/v1/digital-key/offline-lease/issue",{"lease_id":lease_id,"device_id":dev_id,"vehicle_id":veh_id,"gateway_id":gw_id,"authority_checkpoint_id":"0x"+ckpt,"allowed_actions":["UNLOCK"],"validity_start":rfc3339_plus(-60),"validity_end":rfc3339_plus(3600),"max_use_count":2,"capability_epoch_at_issue":42,"trust_epoch_at_issue":7},token=tok)
    ok("N1 issue lease -> 200",st==200,"status=%s"%st)
    # N2 forged device receipt (different key)
    seq,counter,ts=1,200,int(time.time())
    dev={"device_id":dev_id,"lease_id":lease_id,"vehicle_id":veh_id,"gateway_id":gw_id,"action":"UNLOCK","sequence_no":seq,"counter":counter,"status":"ALLOW","verified_at_unix":ts}
    forged_priv,_=gen_device_key(); devrc_forged=mint_device_receipt(forged_priv,dev)
    gwrc=gateway_receipt({"gateway_id":gw_id,"lease_id":lease_id,"device_id":dev_id,"vehicle_id":veh_id,"action":"UNLOCK","sequence_no":seq,"counter":counter,"status":"ALLOW","verified_at_unix":ts})
    op_forged="op-forged-"+suffix
    st,res=req("POST",BASE+"/api/v1/digital-key/offline-lease/reconcile",{"lease_id":lease_id,"operation_id":op_forged,"slots":[{"slot_id":"NS-"+suffix+"-f","sequence_no":seq,"counter_value":counter,"requested_action":"UNLOCK","device_receipt":devrc_forged,"gateway_receipt":gwrc}]},token=tok)
    data=res.get("data") or {}
    ok("N2 forged device receipt reconcile -> 200",st==200,"status=%s body=%s"%(st,json.dumps(res)[:180]))
    ok("N2 forged receipt NOT matched (reconciled=0)",data.get("reconciled")==0,"reconciled=%s msg=%s"%(data.get("reconciled"),data.get("message") or ""))
    ok("N2 forged receipt flags dispute",data.get("disputed") is True,"disputed=%s"%data.get("disputed"))
    c2=conn.cursor()
    ev=[]
    for _ in range(8):
        c2.execute("SELECT event_type FROM evidence_events WHERE operation_id=%s",(op_forged,))
        ev=[r[0] for r in c2.fetchall()]
        if ev: break
        time.sleep(1)
    ok("N2 emits OFFLINE_DK_RECONCILE_INVALID (not _OK)","OFFLINE_DK_RECONCILE_INVALID" in ev and "OFFLINE_DK_RECONCILE_OK" not in ev,"ev=%s"%ev)
    c2.execute("SELECT status FROM offline_dk_leases WHERE lease_id=%s",(lease_id,))
    lrow=c2.fetchone()
    ok("N2 forged reconcile transitions lease to REVOKED/SUSPENDED",lrow is not None and lrow[0] in ("REVOKED","SUSPENDED"),"lease_status=%s"%(lrow[0] if lrow else None))
    # N3 missing dual receipt -> not matched
    st,res=req("POST",BASE+"/api/v1/digital-key/offline-lease/reconcile",{"lease_id":lease_id,"operation_id":"op-norec-"+suffix,"slots":[{"slot_id":"NS-"+suffix+"-nr","sequence_no":2,"counter_value":201,"requested_action":"UNLOCK","device_receipt":None,"gateway_receipt":None}]},token=tok)
    data=res.get("data") or {}
    ok("N3 reconcile with missing dual receipt not matched",data.get("reconciled") in (0,None),"reconciled=%s msg=%s"%(data.get("reconciled"),data.get("message") or ""))
    conn.close()
    print("RESULT PASS=%d FAIL=%d"%(PASS,FAIL)); sys.exit(0 if FAIL==0 else 1)
if __name__=="__main__": main()
