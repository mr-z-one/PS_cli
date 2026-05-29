select path from http_requests
               where
                   jsonb_path_exists(response_headers, '$.** ? (exists(@."%s"))')

