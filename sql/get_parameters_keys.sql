SELECT distinct
    jsonb_path_query(parameters, '$.** ?((@.type() == "object")).keyvalue().key')
                    from http_requests