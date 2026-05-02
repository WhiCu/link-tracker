      █ read

        ✓ GET /links → 200
        ✓ GET /links → has links array

      █ mutate

        ✓ POST /links → 200 or 409
        ✓ DELETE /links → 200

      checks.........................: 100.00% ✓ 345454     ✗ 0     
      count_get_links................: 171041  407.213086/s
      count_post_links...............: 1686    4.014016/s
      data_received..................: 1.5 GB  3.6 MB/s
      data_sent......................: 23 MB   54 kB/s
      group_duration.................: avg=2.82ms  med=2.18ms  p(90)=4ms     p(99)=9.58ms  min=511µs    max=251.01ms
      http_req_blocked...............: avg=633ns   med=0s      p(90)=0s      p(99)=0s      min=0s       max=45.92ms 
      http_req_connecting............: avg=33ns    med=0s      p(90)=0s      p(99)=0s      min=0s       max=999.9µs 
      http_req_duration..............: avg=2.25ms  med=2ms     p(90)=3.14ms  p(99)=6.99ms  min=510µs    max=167.37ms
        { expected_response:true }...: avg=2.25ms  med=2ms     p(90)=3.14ms  p(99)=6.99ms  min=510µs    max=167.37ms
      ✓ { scenario:links }...........: avg=2.25ms  med=2ms     p(90)=3.14ms  p(99)=6.99ms  min=510µs    max=167.37ms
    ✓ http_req_failed................: 0.00%   ✓ 0          ✗ 174413
      http_req_receiving.............: avg=66.28µs med=0s      p(90)=0s      p(99)=1ms     min=0s       max=97.25ms 
      http_req_sending...............: avg=1.96µs  med=0s      p(90)=0s      p(99)=0s      min=0s       max=23.42ms 
      http_req_tls_handshaking.......: avg=0s      med=0s      p(90)=0s      p(99)=0s      min=0s       max=0s      
      http_req_waiting...............: avg=2.18ms  med=2ms     p(90)=3ms     p(99)=6.99ms  min=509.49µs max=167.37ms
      http_reqs......................: 174413  415.241117/s
      http_status_codes..............: 174413  415.241117/s
      iteration_duration.............: avg=33.34ms med=33.01ms p(90)=49.08ms p(99)=53.83ms min=11.44ms  max=280.6ms 
      iterations.....................: 172727  411.227101/s
      latency_del_links..............: avg=5.69ms  med=4.77ms  p(90)=6.99ms  p(99)=34ms    min=2.99ms   max=161.03ms
      latency_get_links..............: avg=2.18ms  med=2ms     p(90)=3ms     p(99)=6ms     min=510µs    max=121.15ms
      latency_post_links.............: avg=6.35ms  med=5ms     p(90)=8ms     p(99)=35.27ms min=2.98ms   max=167.37ms
      status_200.....................: 174413  415.241117/s
      vus............................: 1       min=0        max=16  
      vus_max........................: 16      min=16       max=16  
────────────────────────────────────────────────────────────────────────
  LOAD TEST REPORT — NO_CACHE
────────────────────────────────────────────────────────────────────────
  Configuration
  Peak VUs                                         16
  Ramp-up duration                                 1m
  Stage duration                                   5m
  Total DB chats                                 1000
  Links per chat                                  100
  Total DB links                               100000
────────────────────────────────────────────────────────────────────────
  ┌── GET /links
  RPS                                           407.2
  Avg latency, ms                                 2.2
  p50 latency, ms                                   2
  p99 latency, ms                                   6
  HTTP 200                                     174413
  HTTP 500                                         --
  HTTP 502                                         --
  HTTP 504                                         --
  Other errors                                     --
  Checks pass rate                               100%

  ┌── POST /links + DELETE /links (write cycle)
  RPS                                               4
  Avg latency, ms                                 6.4
  p50 latency, ms                                   5
  p99 latency, ms                                35.3
  HTTP 200                                     174413
  HTTP 500                                         --
  HTTP 502                                         --
  HTTP 504                                         --
  Other errors                                     --
  Checks pass rate                               100%
────────────────────────────────────────────────────────────────────────

  TOP HTTP STATUS CODES:
  ✅ 200    :   174413 requests
