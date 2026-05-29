select path from http_requests
               where
                   jsonb_path_exists(request_headers, '$.** ? (exists(@."%s"))')

