package onhost

// The fake agents these tests drive. Each is the script of the feature whose test runs here again for a project on
// its computer.

const coordStreaming = `{"rules":[
 {"match":["chat.message","Plan the launch"],"steps":[
   {"think":"The person wants a launch plan. I should look at the threads first and then answer.","chunk_ms":150},
   {"mcp":"list_threads","args":{}},
   {"text":"Here is the plan: ship the site on Monday, then send the email on Tuesday, then watch the numbers all week.","chunk_ms":150}]}
]}`

const coordBasic = `{"rules":[
 {"match":["chat.message","Write hello"],"steps":[
   {"mcp":"start_thread","args":{"title":"Write hello file","goal":"Create hello.txt containing hi","needs":{"kind":"code"}}},
   {"mcp":"post_message","args":{"text":"Started a thread to write the file.","thread_refs":["{{last.thread}}"]}}]},
 {"match":["thread.idle"],"steps":[
   {"mcp":"post_message","args":{"text":"Done: {{env.text}}"}},
   {"mcp":"resolve_thread","args":{"thread":"{{env.id}}"}}]}
]}`

const workerBasic = `{"rules":[
 {"match":["hello.txt"],"steps":[
   {"mcp":"post_progress","args":{"checklist":[{"text":"Write the file","state":"now"},{"text":"Check it","state":"todo"}]}},
   {"think":"I will write the file."},
   {"tool":"Write","input":{"file_path":"hello.txt","content":"hi"}},
   {"tool":"Bash","input":{"command":"cat hello.txt","description":"Show the file"}},
   {"mcp":"post_progress","args":{"checklist":[{"text":"Write the file","state":"done"},{"text":"Check it","state":"done"}]}},
   {"mcp":"report_output","args":{"kind":"pr","name":"#1 hello.txt","url":"https://example.com/acme/web/pull/1"}},
   {"text":"Wrote hello.txt with hi in it."}]}
]}`

const workerLong = `{"rules":[
 {"match":["start: long","another computer"],"steps":[{"text":"Picked up where it stopped."}]},
 {"match":["start: long"],"steps":[{"text":"Working on it."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: steady"],"steps":[
   {"text":"step one"},{"tool":"Bash","input":{"command":"echo one","description":"First"}},{"sleep_ms":4000},
   {"tool":"Bash","input":{"command":"echo two","description":"Second"}},{"text":"All steps done."}]}
]}`

const workerApprovals = `{"rules":[
 {"match":["start: push"],"steps":[
   {"tool":"Bash","input":{"command":"git push origin main 2>/dev/null; echo pushed","description":"Push the branch"}},
   {"text":"push step done"}]},
 {"match":["start: wipe"],"steps":[
   {"tool":"Bash","input":{"command":"rm -rf /","description":"Wipe"}},
   {"text":"wipe step done"}]},
 {"match":["start: outside"],"steps":[
   {"tool":"Write","input":{"file_path":"/tmp/outside-e2e.txt","content":"x"}},
   {"text":"outside step done"}]}
]}`
