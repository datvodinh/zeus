package kit

const WorkerChat = `{"rules":[
 {"match":["start: chat"],"steps":[{"text":"First turn done."}]},
 {"match":["Can you add a second line?"],"steps":[{"text":"Added the second line."}]},
 {"match":["New message: one more thing"],"steps":[{"text":"Resumed and did one more thing."}]},
 {"match":["start: figma"],"steps":[{"text":"Opened Figma."}]},
 {"match":["start: model"],"steps":[{"text":"On the first model."}]},
 {"match":["which model"],"steps":[{"text":"Still here."}]}
]}`
