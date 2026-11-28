-- Local schema verification only. No source content is touched; all fixtures roll back.
BEGIN;
DO $$
DECLARE request_uuid UUID; changed INTEGER;
BEGIN
  INSERT INTO content_change_requests(entity_type,entity_id,content_title,requested_fields,proposed_change,reason,requester_subject,requester_name)
  VALUES ('news','a5c0713b-0628-4e23-a1cd-9b98204f6680','QA isolated','title','New title','Schema verification','qa-local-content-change','QA') RETURNING id INTO request_uuid;
  INSERT INTO content_change_request_events(request_id,action,actor_subject,actor_name,note,request_version)
  VALUES(request_uuid,'pending','qa-local-content-change','QA','Created',1);
  BEGIN
    INSERT INTO content_change_requests(entity_type,entity_id,content_title,requested_fields,proposed_change,reason,requester_subject,requester_name)
    VALUES ('news','a5c0713b-0628-4e23-a1cd-9b98204f6680','QA duplicate','title','New title','Schema verification','qa-local-content-change','QA');
    RAISE EXCEPTION 'Duplicate active request was accepted';
  EXCEPTION WHEN unique_violation THEN NULL;
  END;
  UPDATE content_change_requests SET status='approved',version=version+1 WHERE id=request_uuid AND version=1 AND status='pending';
  GET DIAGNOSTICS changed = ROW_COUNT;
  IF changed <> 1 THEN RAISE EXCEPTION 'Versioned decision failed'; END IF;
  INSERT INTO content_change_request_events(request_id,action,actor_subject,actor_name,note,request_version)
  VALUES(request_uuid,'approved','qa-other-admin','QA Admin','Approved',2);
  UPDATE content_change_requests SET status='rejected',version=version+1 WHERE id=request_uuid AND version=1 AND status='pending';
  GET DIAGNOSTICS changed = ROW_COUNT;
  IF changed <> 0 THEN RAISE EXCEPTION 'Stale decision overwrote current decision'; END IF;
  BEGIN
    UPDATE content_change_requests SET status='completed',version=3 WHERE id=request_uuid;
    INSERT INTO content_change_request_events(request_id,action,actor_subject,actor_name,note,request_version)
    VALUES('b5c0713b-0628-4e23-a1cd-9b98204f6680','completed','qa-other-admin','QA Admin','Invalid event reference',3);
  EXCEPTION WHEN foreign_key_violation THEN NULL;
  END;
  IF NOT EXISTS(SELECT 1 FROM content_change_requests WHERE id=request_uuid AND status='approved' AND version=2) THEN
    RAISE EXCEPTION 'Failed audit event did not roll back its decision';
  END IF;
  IF (SELECT count(*) FROM content_change_request_events WHERE request_id=request_uuid) <> 2 THEN
    RAISE EXCEPTION 'Request history is incomplete';
  END IF;
END $$;
ROLLBACK;
