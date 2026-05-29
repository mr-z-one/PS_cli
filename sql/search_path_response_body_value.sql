select PATH,id from http_requests where
                  jsonb_path_exists(response_body_json, '$.** ? (@ like_regex "eyJ0eXAiOiJKV1QiLCJhbGciOiJSUzI1NiJ9" flag "i")')