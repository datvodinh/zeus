//! Stream names, as the broker spells them.

pub fn chat_stream(project: &str) -> String {
    format!("chat:{project}")
}
pub fn thread_stream(thread: &str) -> String {
    format!("thread:{thread}")
}
pub const INBOX: &str = "inbox";
pub const FLEET: &str = "fleet";

#[cfg(test)]
mod tests {
    use super::{FLEET, INBOX, chat_stream, thread_stream};

    #[test]
    fn stream_names_are_spelled_as_the_broker_spells_them() {
        assert_eq!(chat_stream("p1"), "chat:p1");
        assert_eq!(thread_stream("t1"), "thread:t1");
        assert_eq!(INBOX, "inbox");
        assert_eq!(FLEET, "fleet");
    }

    #[test]
    fn a_stream_name_keeps_the_id_as_given() {
        assert_eq!(chat_stream(""), "chat:");
        assert_eq!(thread_stream("a:b c"), "thread:a:b c");
    }
}
