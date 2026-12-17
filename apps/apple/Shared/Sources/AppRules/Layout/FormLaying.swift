/// New Project's form in the room it is given (component 54): what the sheet has under its header and over Create,
/// which is little while the keyboard is up. The face is the Mochi and the name, the row is the Coordinator's.
public enum FormLaying {
    /// The least height a list of repositories is shown in.
    public static let least: Double = 120

    /// Whether the whole form scrolls. It does when the face, the row and the least of the list have no room: a list
    /// left with less would be a sliver nobody can reach.
    public static func scrolls(room: Double, face: Double, row: Double, list: Bool) -> Bool {
        room > 0 && face + row + (list ? least : 0) > room
    }

    /// The height the list scrolls in when the form does not.
    public static func list(room: Double, face: Double, row: Double) -> Double {
        max(0, room - face - row)
    }
}
