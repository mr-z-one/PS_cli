SELECT distinct
    jsonb_path_query(request_body_json, '$.** ?((@.type() == "object")).keyvalue().key')
                    from http_requests