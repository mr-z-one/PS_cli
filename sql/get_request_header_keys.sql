SELECT distinct
    jsonb_path_query(request_headers, '$.** ?((@.type() == "object")).keyvalue().key')
                    from http_requests