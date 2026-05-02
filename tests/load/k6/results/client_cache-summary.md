      █ read

        ✓ GET /links → 200
        ✓ GET /links → has links array

      █ mutate

        ✓ POST /links → 200 or 409
        ✓ DELETE /links → 200

      checks.........................: 100.00% ✓ 360818     ✗ 0     
      count_get_links................: 178617  425.251988/s
      count_post_links...............: 1792    4.2664/s
      data_received..................: 1.2 GB  2.8 MB/s
      data_sent......................: 24 MB   56 kB/s
      group_duration.................: avg=1.37ms   med=1.02ms  p(90)=1.99ms  p(99)=8.98ms  min=0s     max=174.95ms
      http_req_blocked...............: avg=323ns    med=0s      p(90)=0s      p(99)=0s      min=0s     max=4.27ms  
      http_req_connecting............: avg=19ns     med=0s      p(90)=0s      p(99)=0s      min=0s     max=1.02ms  
      http_req_duration..............: avg=957.09µs med=999.1µs p(90)=1.14ms  p(99)=5.22ms  min=0s     max=160.99ms
        { expected_response:true }...: avg=957.09µs med=999.1µs p(90)=1.14ms  p(99)=5.22ms  min=0s     max=160.99ms
      ✓ { scenario:links }...........: avg=957.09µs med=999.1µs p(90)=1.14ms  p(99)=5.22ms  min=0s     max=160.99ms
    ✓ http_req_failed................: 0.00%   ✓ 0          ✗ 182201
      http_req_receiving.............: avg=70.53µs  med=0s      p(90)=5.9µs   p(99)=1ms     min=0s     max=55.38ms 
      http_req_sending...............: avg=1.88µs   med=0s      p(90)=0s      p(99)=0s      min=0s     max=59.04ms 
      http_req_tls_handshaking.......: avg=0s       med=0s      p(90)=0s      p(99)=0s      min=0s     max=0s      
      http_req_waiting...............: avg=884.67µs med=984.4µs p(90)=1.09ms  p(99)=5ms     min=0s     max=160.99ms
      http_reqs......................: 182201  433.784788/s
      http_status_codes..............: 182201  433.784788/s
      iteration_duration.............: avg=31.92ms  med=31.99ms p(90)=47.99ms p(99)=51.81ms min=10.1ms max=218.37ms
      iterations.....................: 180409  429.518388/s
      latency_del_links..............: avg=5.54ms   med=4.51ms  p(90)=6.75ms  p(99)=27.01ms min=2.99ms max=160.99ms
      latency_get_links..............: avg=856.3µs  med=998.9µs p(90)=1.08ms  p(99)=3.17ms  min=0s     max=147.15ms
      latency_post_links.............: avg=6.41ms   med=4.99ms  p(90)=8.56ms  p(99)=33.01ms min=3.58ms max=148.04ms
      status_200.....................: 182201  433.784788/s
      vus............................: 1       min=0        max=16  
      vus_max........................: 16      min=16       max=16  
────────────────────────────────────────────────────────────────────────
  LOAD TEST REPORT — CLIENT_CACHE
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
  RPS                                           425.3
  Avg latency, ms                                 0.9
  p50 latency, ms                                   1
  p99 latency, ms                                 3.2
  HTTP 200                                     182201
  HTTP 500                                         --
  HTTP 502                                         --
  HTTP 504                                         --
  Other errors                                     --
  Checks pass rate                               100%

  ┌── POST /links + DELETE /links (write cycle)
  RPS                                             4.3
  Avg latency, ms                                 6.4
  p50 latency, ms                                   5
  p99 latency, ms                                  33
  HTTP 200                                     182201
  HTTP 500                                         --
  HTTP 502                                         --
  HTTP 504                                         --
  Other errors                                     --
  Checks pass rate                               100%
────────────────────────────────────────────────────────────────────────

  TOP HTTP STATUS CODES:
  ✅ 200    :   182201 requests
