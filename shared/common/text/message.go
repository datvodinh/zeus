package text

import "google.golang.org/protobuf/reflect/protoreflect"

// InMessage replaces every text in m, however deep it is, by what do makes of it.
func InMessage(m protoreflect.Message, do func(string) string) {
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case fd.IsList():
			l := v.List()
			for i := range l.Len() {
				switch fd.Kind() {
				case protoreflect.StringKind:
					l.Set(i, protoreflect.ValueOfString(do(l.Get(i).String())))
				case protoreflect.MessageKind, protoreflect.GroupKind:
					InMessage(l.Get(i).Message(), do)
				default:
				}
			}
		case fd.IsMap():
			mp := v.Map()
			mp.Range(func(k protoreflect.MapKey, mv protoreflect.Value) bool {
				switch fd.MapValue().Kind() {
				case protoreflect.StringKind:
					mp.Set(k, protoreflect.ValueOfString(do(mv.String())))
				case protoreflect.MessageKind, protoreflect.GroupKind:
					InMessage(mv.Message(), do)
				default:
				}
				return true
			})
		case fd.Kind() == protoreflect.StringKind:
			m.Set(fd, protoreflect.ValueOfString(do(v.String())))
		case fd.Kind() == protoreflect.MessageKind || fd.Kind() == protoreflect.GroupKind:
			InMessage(v.Message(), do)
		default:
		}
		return true
	})
}
