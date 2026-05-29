select distinct
    jsonb_path_query(response_headers, '$.** ?((@.type() == "object")).keyvalue().key')
        from http_requests