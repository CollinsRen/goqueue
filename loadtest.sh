#!/bin/bash

BASE_URL="http://localhost:8080"
NUM_JOBS=${1:-100}
CONCURRENCY=${2:-10}

echo "🚀 GoQueue Load Test"
echo "Submitting $NUM_JOBS jobs with concurrency $CONCURRENCY"
echo "----------------------------------------"

start_time=$(date +%s)
echo "🧹 Clearing previous jobs..."
curl -s -X DELETE "$BASE_URL/jobs" > /dev/null
sleep 1

submit_job() {
    local i=$1
    local job_types=("send_email" "resize_image" "generate_report")
    local job_type=${job_types[$((RANDOM % 3))]}

    curl -s -X POST "$BASE_URL/jobs" \
        -H "Content-Type: application/json" \
        -d "{
            \"type\": \"$job_type\",
            \"payload\": {
                \"to\": \"user$i@example.com\",
                \"subject\": \"Load Test $i\",
                \"body\": \"Test\",
                \"image_url\": \"http://example.com/image$i.jpg\",
                \"width\": $((RANDOM % 1000 + 100)),
                \"height\": $((RANDOM % 1000 + 100)),
                \"report_type\": \"monthly\",
                \"date_range\": \"2024-01\"
            },
            \"priority\": $((RANDOM % 3)),
            \"max_retries\": 3
        }" > /dev/null
}

export -f submit_job
export BASE_URL

seq $NUM_JOBS | xargs -P $CONCURRENCY -I {} bash -c 'submit_job "$@"' _ {}

echo "✅ All $NUM_JOBS jobs submitted"
echo ""
echo "📊 Polling results every 5 seconds..."
echo ""

for check in {1..24}; do
    sleep 5
    completed=$(curl -s "$BASE_URL/jobs?status=completed&limit=500" | grep -o '"id"' | wc -l | tr -d ' ')
    failed=$(curl -s "$BASE_URL/jobs?status=failed&limit=500" | grep -o '"id"' | wc -l | tr -d ' ')
    pending=$(curl -s "$BASE_URL/jobs?status=pending&limit=500" | grep -o '"id"' | wc -l | tr -d ' ')
    running=$(curl -s "$BASE_URL/jobs?status=running&limit=500" | grep -o '"id"' | wc -l | tr -d ' ')
    elapsed_now=$(( $(date +%s) - start_time ))
    echo "[${elapsed_now}s] Pending: $pending | Running: $running | Completed: $completed | Failed: $failed"
    if [ "$pending" -eq 0 ] && [ "$running" -eq 0 ]; then
        echo ""
        echo "✅ Queue fully drained!"
        break
    fi
done

end_time=$(date +%s)
elapsed=$((end_time - start_time))
echo ""
echo "⏱️  Total time: ${elapsed}s"
echo "📈 Throughput: $((NUM_JOBS / elapsed)) jobs/sec"