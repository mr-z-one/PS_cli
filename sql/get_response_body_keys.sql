SELECT distinct
    jsonb_path_query(response_body_json, '$.** ?((@.type() == "object")).keyvalue().key')
                    from http_requests