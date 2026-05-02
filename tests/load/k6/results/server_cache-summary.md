      █ read

        ✓ GET /links → 200
        ✓ GET /links → has links array

      █ mutate

        ✓ POST /links → 200 or 409
        ✓ DELETE /links → 200

      checks.........................: 100.00% ✓ 353921     ✗ 0     
      count_get_links................: 175155  417.016678/s
      count_post_links...............: 1806    4.299804/s
      data_received..................: 1.2 GB  2.7 MB/s
      data_sent......................: 23 MB   55 kB/s
      group_duration.................: avg=1.96ms  med=1.57ms p(90)=2.99ms  p(99)=11ms    min=0s      max=397.99ms
      http_req_blocked...............: avg=521ns   med=0s     p(90)=0s      p(99)=0s      min=0s      max=7.18ms  
      http_req_connecting............: avg=41ns    med=0s     p(90)=0s      p(99)=0s      min=0s      max=1.12ms  
      http_req_duration..............: avg=1.6ms   med=1ms    p(90)=2ms     p(99)=8ms     min=0s      max=386.99ms
        { expected_response:true }...: avg=1.6ms   med=1ms    p(90)=2ms     p(99)=8ms     min=0s      max=386.99ms
      ✓ { scenario:links }...........: avg=1.6ms   med=1ms    p(90)=2ms     p(99)=8ms     min=0s      max=386.99ms
    ✓ http_req_failed................: 0.00%   ✓ 1          ✗ 178765
      http_req_receiving.............: avg=59.59µs med=0s     p(90)=0s      p(99)=1ms     min=0s      max=75.31ms 
      http_req_sending...............: avg=2.37µs  med=0s     p(90)=0s      p(99)=0s      min=0s      max=38.08ms 
      http_req_tls_handshaking.......: avg=0s      med=0s     p(90)=0s      p(99)=0s      min=0s      max=0s      
      http_req_waiting...............: avg=1.54ms  med=1ms    p(90)=2ms     p(99)=7.99ms  min=0s      max=386.99ms
      http_reqs......................: 178766  425.613904/s
      http_status_codes..............: 178766  425.613904/s
      iteration_duration.............: avg=32.54ms med=32ms   p(90)=48.43ms p(99)=53ms    min=10.66ms max=434ms   
      iterations.....................: 176961  421.316481/s
      latency_del_links..............: avg=6.91ms  med=5ms    p(90)=7.99ms  p(99)=47.43ms min=2.99ms  max=386.99ms
      latency_get_links..............: avg=1.48ms  med=1ms    p(90)=2ms     p(99)=6.54ms  min=0s      max=301.99ms
      latency_post_links.............: avg=8.27ms  med=5.31ms p(90)=10ms    p(99)=66.77ms min=3.3ms   max=276.75ms
      status_200.....................: 178765  425.611523/s
      status_other...................: 1       0.002381/s
      vus............................: 1       min=0        max=16  
      vus_max........................: 16      min=16       max=16  
────────────────────────────────────────────────────────────────────────
  LOAD TEST REPORT — SERVER_CACHE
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
  RPS                                             417
  Avg latency, ms                                 1.5
  p50 latency, ms                                   1
  p99 latency, ms                                 6.5
  HTTP 200                                     178765
  HTTP 500                                         --
  HTTP 502                                         --
  HTTP 504                                         --
  Other errors                                      1
  Checks pass rate                               100%

  ┌── POST /links + DELETE /links (write cycle)
  RPS                                             4.3
  Avg latency, ms                                 8.3
  p50 latency, ms                                 5.3
  p99 latency, ms                                66.8
  HTTP 200                                     178765
  HTTP 500                                         --
  HTTP 502                                         --
  HTTP 504                                         --
  Other errors                                      1
  Checks pass rate                               100%
────────────────────────────────────────────────────────────────────────

  TOP HTTP STATUS CODES:
  ✅ 200    :   178765 requests
  ⚠️ 4xx/5xx :        1 requests
