//! Stream names, as the broker spells them.

pub fn chat_stream(project: &str) -> String {
    format!("chat:{project}")
}
pub fn thread_stream(thread: &str) -> String {
    format!("thread:{thread}")
}
pub const INBOX: &str = "inbox";
pub const FLEET: &str = "fleet";
