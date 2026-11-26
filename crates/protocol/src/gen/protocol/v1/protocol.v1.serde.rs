// @generated
impl serde::Serialize for Accepted {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Accepted", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Accepted {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Accepted;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Accepted")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Accepted, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Accepted {
                    id: id__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Accepted", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Agent {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        if !self.login.is_empty() {
            len += 1;
        }
        if !self.login_env.is_empty() {
            len += 1;
        }
        if !self.machines.is_empty() {
            len += 1;
        }
        if self.max_parallel != 0 {
            len += 1;
        }
        if self.auto_tests {
            len += 1;
        }
        if self.auto_edits {
            len += 1;
        }
        if self.auto_packages {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Agent", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        if !self.login.is_empty() {
            struct_ser.serialize_field("login", &self.login)?;
        }
        if !self.login_env.is_empty() {
            struct_ser.serialize_field("loginEnv", &self.login_env)?;
        }
        if !self.machines.is_empty() {
            struct_ser.serialize_field("machines", &self.machines)?;
        }
        if self.max_parallel != 0 {
            struct_ser.serialize_field("maxParallel", &self.max_parallel)?;
        }
        if self.auto_tests {
            struct_ser.serialize_field("autoTests", &self.auto_tests)?;
        }
        if self.auto_edits {
            struct_ser.serialize_field("autoEdits", &self.auto_edits)?;
        }
        if self.auto_packages {
            struct_ser.serialize_field("autoPackages", &self.auto_packages)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Agent {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "harness",
            "model",
            "login",
            "login_env",
            "loginEnv",
            "machines",
            "max_parallel",
            "maxParallel",
            "auto_tests",
            "autoTests",
            "auto_edits",
            "autoEdits",
            "auto_packages",
            "autoPackages",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Harness,
            Model,
            Login,
            LoginEnv,
            Machines,
            MaxParallel,
            AutoTests,
            AutoEdits,
            AutoPackages,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "harness" => Ok(GeneratedField::Harness),
                            "model" => Ok(GeneratedField::Model),
                            "login" => Ok(GeneratedField::Login),
                            "loginEnv" | "login_env" => Ok(GeneratedField::LoginEnv),
                            "machines" => Ok(GeneratedField::Machines),
                            "maxParallel" | "max_parallel" => Ok(GeneratedField::MaxParallel),
                            "autoTests" | "auto_tests" => Ok(GeneratedField::AutoTests),
                            "autoEdits" | "auto_edits" => Ok(GeneratedField::AutoEdits),
                            "autoPackages" | "auto_packages" => Ok(GeneratedField::AutoPackages),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Agent;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Agent")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Agent, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut harness__ = None;
                let mut model__ = None;
                let mut login__ = None;
                let mut login_env__ = None;
                let mut machines__ = None;
                let mut max_parallel__ = None;
                let mut auto_tests__ = None;
                let mut auto_edits__ = None;
                let mut auto_packages__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Login => {
                            if login__.is_some() {
                                return Err(serde::de::Error::duplicate_field("login"));
                            }
                            login__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LoginEnv => {
                            if login_env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("loginEnv"));
                            }
                            login_env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machines => {
                            if machines__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            machines__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MaxParallel => {
                            if max_parallel__.is_some() {
                                return Err(serde::de::Error::duplicate_field("maxParallel"));
                            }
                            max_parallel__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::AutoTests => {
                            if auto_tests__.is_some() {
                                return Err(serde::de::Error::duplicate_field("autoTests"));
                            }
                            auto_tests__ = Some(map_.next_value()?);
                        }
                        GeneratedField::AutoEdits => {
                            if auto_edits__.is_some() {
                                return Err(serde::de::Error::duplicate_field("autoEdits"));
                            }
                            auto_edits__ = Some(map_.next_value()?);
                        }
                        GeneratedField::AutoPackages => {
                            if auto_packages__.is_some() {
                                return Err(serde::de::Error::duplicate_field("autoPackages"));
                            }
                            auto_packages__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Agent {
                    id: id__.unwrap_or_default(),
                    harness: harness__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                    login: login__.unwrap_or_default(),
                    login_env: login_env__.unwrap_or_default(),
                    machines: machines__.unwrap_or_default(),
                    max_parallel: max_parallel__.unwrap_or_default(),
                    auto_tests: auto_tests__.unwrap_or_default(),
                    auto_edits: auto_edits__.unwrap_or_default(),
                    auto_packages: auto_packages__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Agent", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AgentDelete {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.AgentDelete", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AgentDelete {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AgentDelete;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.AgentDelete")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AgentDelete, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(AgentDelete {
                    id: id__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.AgentDelete", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AgentList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.AgentList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AgentList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AgentList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.AgentList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AgentList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(AgentList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.AgentList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AgentMessage {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.text.is_empty() {
            len += 1;
        }
        if self.append {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.AgentMessage", len)?;
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if self.append {
            struct_ser.serialize_field("append", &self.append)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AgentMessage {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "text",
            "append",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Text,
            Append,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "text" => Ok(GeneratedField::Text),
                            "append" => Ok(GeneratedField::Append),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AgentMessage;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.AgentMessage")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AgentMessage, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut text__ = None;
                let mut append__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Append => {
                            if append__.is_some() {
                                return Err(serde::de::Error::duplicate_field("append"));
                            }
                            append__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(AgentMessage {
                    text: text__.unwrap_or_default(),
                    append: append__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.AgentMessage", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AgentSet {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.agent.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.AgentSet", len)?;
        if let Some(v) = self.agent.as_ref() {
            struct_ser.serialize_field("agent", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AgentSet {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "agent",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Agent,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "agent" => Ok(GeneratedField::Agent),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AgentSet;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.AgentSet")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AgentSet, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut agent__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Agent => {
                            if agent__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agent"));
                            }
                            agent__ = map_.next_value()?;
                        }
                    }
                }
                Ok(AgentSet {
                    agent: agent__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.AgentSet", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AgentToolCall {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.tool.is_empty() {
            len += 1;
        }
        if !self.args_json.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.AgentToolCall", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.tool.is_empty() {
            struct_ser.serialize_field("tool", &self.tool)?;
        }
        if !self.args_json.is_empty() {
            struct_ser.serialize_field("argsJson", &self.args_json)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AgentToolCall {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "tool",
            "args_json",
            "argsJson",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Tool,
            ArgsJson,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "tool" => Ok(GeneratedField::Tool),
                            "argsJson" | "args_json" => Ok(GeneratedField::ArgsJson),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AgentToolCall;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.AgentToolCall")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AgentToolCall, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut tool__ = None;
                let mut args_json__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Tool => {
                            if tool__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tool"));
                            }
                            tool__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ArgsJson => {
                            if args_json__.is_some() {
                                return Err(serde::de::Error::duplicate_field("argsJson"));
                            }
                            args_json__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(AgentToolCall {
                    run: run__.unwrap_or_default(),
                    tool: tool__.unwrap_or_default(),
                    args_json: args_json__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.AgentToolCall", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AgentToolResult {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.result_json.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.AgentToolResult", len)?;
        if !self.result_json.is_empty() {
            struct_ser.serialize_field("resultJson", &self.result_json)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AgentToolResult {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "result_json",
            "resultJson",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            ResultJson,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "resultJson" | "result_json" => Ok(GeneratedField::ResultJson),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AgentToolResult;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.AgentToolResult")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AgentToolResult, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut result_json__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::ResultJson => {
                            if result_json__.is_some() {
                                return Err(serde::de::Error::duplicate_field("resultJson"));
                            }
                            result_json__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(AgentToolResult {
                    result_json: result_json__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.AgentToolResult", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Agents {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.agents.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Agents", len)?;
        if !self.agents.is_empty() {
            struct_ser.serialize_field("agents", &self.agents)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Agents {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "agents",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Agents,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "agents" => Ok(GeneratedField::Agents),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Agents;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Agents")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Agents, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut agents__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Agents => {
                            if agents__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agents"));
                            }
                            agents__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Agents {
                    agents: agents__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Agents", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Approval {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.project.is_empty() {
            len += 1;
        }
        if !self.project_name.is_empty() {
            len += 1;
        }
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.thread_title.is_empty() {
            len += 1;
        }
        if !self.machine.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.action.is_empty() {
            len += 1;
        }
        if !self.detail.is_empty() {
            len += 1;
        }
        if !self.cwd.is_empty() {
            len += 1;
        }
        if !self.risk.is_empty() {
            len += 1;
        }
        if !self.why.is_empty() {
            len += 1;
        }
        if self.created_ms != 0 {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if !self.status.is_empty() {
            len += 1;
        }
        if !self.decided_by.is_empty() {
            len += 1;
        }
        if self.count != 0 {
            len += 1;
        }
        if !self.facts.is_empty() {
            len += 1;
        }
        if !self.from_thread.is_empty() {
            len += 1;
        }
        if !self.from_title.is_empty() {
            len += 1;
        }
        if !self.node_name.is_empty() {
            len += 1;
        }
        if self.write {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Approval", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if !self.project_name.is_empty() {
            struct_ser.serialize_field("projectName", &self.project_name)?;
        }
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.thread_title.is_empty() {
            struct_ser.serialize_field("threadTitle", &self.thread_title)?;
        }
        if !self.machine.is_empty() {
            struct_ser.serialize_field("machine", &self.machine)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.action.is_empty() {
            struct_ser.serialize_field("action", &self.action)?;
        }
        if !self.detail.is_empty() {
            struct_ser.serialize_field("detail", &self.detail)?;
        }
        if !self.cwd.is_empty() {
            struct_ser.serialize_field("cwd", &self.cwd)?;
        }
        if !self.risk.is_empty() {
            struct_ser.serialize_field("risk", &self.risk)?;
        }
        if !self.why.is_empty() {
            struct_ser.serialize_field("why", &self.why)?;
        }
        if self.created_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("createdMs", ToString::to_string(&self.created_ms).as_str())?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if !self.status.is_empty() {
            struct_ser.serialize_field("status", &self.status)?;
        }
        if !self.decided_by.is_empty() {
            struct_ser.serialize_field("decidedBy", &self.decided_by)?;
        }
        if self.count != 0 {
            struct_ser.serialize_field("count", &self.count)?;
        }
        if !self.facts.is_empty() {
            struct_ser.serialize_field("facts", &self.facts)?;
        }
        if !self.from_thread.is_empty() {
            struct_ser.serialize_field("fromThread", &self.from_thread)?;
        }
        if !self.from_title.is_empty() {
            struct_ser.serialize_field("fromTitle", &self.from_title)?;
        }
        if !self.node_name.is_empty() {
            struct_ser.serialize_field("nodeName", &self.node_name)?;
        }
        if self.write {
            struct_ser.serialize_field("write", &self.write)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Approval {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "project",
            "project_name",
            "projectName",
            "thread",
            "thread_title",
            "threadTitle",
            "machine",
            "env",
            "harness",
            "action",
            "detail",
            "cwd",
            "risk",
            "why",
            "created_ms",
            "createdMs",
            "expires_ms",
            "expiresMs",
            "status",
            "decided_by",
            "decidedBy",
            "count",
            "facts",
            "from_thread",
            "fromThread",
            "from_title",
            "fromTitle",
            "node_name",
            "nodeName",
            "write",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Project,
            ProjectName,
            Thread,
            ThreadTitle,
            Machine,
            Env,
            Harness,
            Action,
            Detail,
            Cwd,
            Risk,
            Why,
            CreatedMs,
            ExpiresMs,
            Status,
            DecidedBy,
            Count,
            Facts,
            FromThread,
            FromTitle,
            NodeName,
            Write,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "project" => Ok(GeneratedField::Project),
                            "projectName" | "project_name" => Ok(GeneratedField::ProjectName),
                            "thread" => Ok(GeneratedField::Thread),
                            "threadTitle" | "thread_title" => Ok(GeneratedField::ThreadTitle),
                            "machine" => Ok(GeneratedField::Machine),
                            "env" => Ok(GeneratedField::Env),
                            "harness" => Ok(GeneratedField::Harness),
                            "action" => Ok(GeneratedField::Action),
                            "detail" => Ok(GeneratedField::Detail),
                            "cwd" => Ok(GeneratedField::Cwd),
                            "risk" => Ok(GeneratedField::Risk),
                            "why" => Ok(GeneratedField::Why),
                            "createdMs" | "created_ms" => Ok(GeneratedField::CreatedMs),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "status" => Ok(GeneratedField::Status),
                            "decidedBy" | "decided_by" => Ok(GeneratedField::DecidedBy),
                            "count" => Ok(GeneratedField::Count),
                            "facts" => Ok(GeneratedField::Facts),
                            "fromThread" | "from_thread" => Ok(GeneratedField::FromThread),
                            "fromTitle" | "from_title" => Ok(GeneratedField::FromTitle),
                            "nodeName" | "node_name" => Ok(GeneratedField::NodeName),
                            "write" => Ok(GeneratedField::Write),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Approval;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Approval")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Approval, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut project__ = None;
                let mut project_name__ = None;
                let mut thread__ = None;
                let mut thread_title__ = None;
                let mut machine__ = None;
                let mut env__ = None;
                let mut harness__ = None;
                let mut action__ = None;
                let mut detail__ = None;
                let mut cwd__ = None;
                let mut risk__ = None;
                let mut why__ = None;
                let mut created_ms__ = None;
                let mut expires_ms__ = None;
                let mut status__ = None;
                let mut decided_by__ = None;
                let mut count__ = None;
                let mut facts__ = None;
                let mut from_thread__ = None;
                let mut from_title__ = None;
                let mut node_name__ = None;
                let mut write__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ProjectName => {
                            if project_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("projectName"));
                            }
                            project_name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ThreadTitle => {
                            if thread_title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadTitle"));
                            }
                            thread_title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Action => {
                            if action__.is_some() {
                                return Err(serde::de::Error::duplicate_field("action"));
                            }
                            action__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Detail => {
                            if detail__.is_some() {
                                return Err(serde::de::Error::duplicate_field("detail"));
                            }
                            detail__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Cwd => {
                            if cwd__.is_some() {
                                return Err(serde::de::Error::duplicate_field("cwd"));
                            }
                            cwd__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Risk => {
                            if risk__.is_some() {
                                return Err(serde::de::Error::duplicate_field("risk"));
                            }
                            risk__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Why => {
                            if why__.is_some() {
                                return Err(serde::de::Error::duplicate_field("why"));
                            }
                            why__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CreatedMs => {
                            if created_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("createdMs"));
                            }
                            created_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Status => {
                            if status__.is_some() {
                                return Err(serde::de::Error::duplicate_field("status"));
                            }
                            status__ = Some(map_.next_value()?);
                        }
                        GeneratedField::DecidedBy => {
                            if decided_by__.is_some() {
                                return Err(serde::de::Error::duplicate_field("decidedBy"));
                            }
                            decided_by__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Count => {
                            if count__.is_some() {
                                return Err(serde::de::Error::duplicate_field("count"));
                            }
                            count__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Facts => {
                            if facts__.is_some() {
                                return Err(serde::de::Error::duplicate_field("facts"));
                            }
                            facts__ = Some(map_.next_value()?);
                        }
                        GeneratedField::FromThread => {
                            if from_thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("fromThread"));
                            }
                            from_thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::FromTitle => {
                            if from_title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("fromTitle"));
                            }
                            from_title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::NodeName => {
                            if node_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nodeName"));
                            }
                            node_name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Write => {
                            if write__.is_some() {
                                return Err(serde::de::Error::duplicate_field("write"));
                            }
                            write__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Approval {
                    id: id__.unwrap_or_default(),
                    project: project__.unwrap_or_default(),
                    project_name: project_name__.unwrap_or_default(),
                    thread: thread__.unwrap_or_default(),
                    thread_title: thread_title__.unwrap_or_default(),
                    machine: machine__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    harness: harness__.unwrap_or_default(),
                    action: action__.unwrap_or_default(),
                    detail: detail__.unwrap_or_default(),
                    cwd: cwd__.unwrap_or_default(),
                    risk: risk__.unwrap_or_default(),
                    why: why__.unwrap_or_default(),
                    created_ms: created_ms__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    status: status__.unwrap_or_default(),
                    decided_by: decided_by__.unwrap_or_default(),
                    count: count__.unwrap_or_default(),
                    facts: facts__.unwrap_or_default(),
                    from_thread: from_thread__.unwrap_or_default(),
                    from_title: from_title__.unwrap_or_default(),
                    node_name: node_name__.unwrap_or_default(),
                    write: write__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Approval", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ApprovalAsk {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if self.approval.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ApprovalAsk", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if let Some(v) = self.approval.as_ref() {
            struct_ser.serialize_field("approval", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ApprovalAsk {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "approval",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Approval,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "approval" => Ok(GeneratedField::Approval),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ApprovalAsk;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ApprovalAsk")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ApprovalAsk, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut approval__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Approval => {
                            if approval__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approval"));
                            }
                            approval__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ApprovalAsk {
                    run: run__.unwrap_or_default(),
                    approval: approval__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ApprovalAsk", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ApprovalDecision {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.decision.is_empty() {
            len += 1;
        }
        if !self.reason.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ApprovalDecision", len)?;
        if !self.decision.is_empty() {
            struct_ser.serialize_field("decision", &self.decision)?;
        }
        if !self.reason.is_empty() {
            struct_ser.serialize_field("reason", &self.reason)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ApprovalDecision {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "decision",
            "reason",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Decision,
            Reason,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "decision" => Ok(GeneratedField::Decision),
                            "reason" => Ok(GeneratedField::Reason),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ApprovalDecision;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ApprovalDecision")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ApprovalDecision, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut decision__ = None;
                let mut reason__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Decision => {
                            if decision__.is_some() {
                                return Err(serde::de::Error::duplicate_field("decision"));
                            }
                            decision__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Reason => {
                            if reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reason"));
                            }
                            reason__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ApprovalDecision {
                    decision: decision__.unwrap_or_default(),
                    reason: reason__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ApprovalDecision", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ApprovalList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.ApprovalList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ApprovalList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ApprovalList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ApprovalList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ApprovalList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(ApprovalList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ApprovalList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ApprovalRequested {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.approval.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ApprovalRequested", len)?;
        if let Some(v) = self.approval.as_ref() {
            struct_ser.serialize_field("approval", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ApprovalRequested {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "approval",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Approval,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "approval" => Ok(GeneratedField::Approval),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ApprovalRequested;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ApprovalRequested")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ApprovalRequested, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut approval__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Approval => {
                            if approval__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approval"));
                            }
                            approval__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ApprovalRequested {
                    approval: approval__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ApprovalRequested", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ApprovalResolve {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.decision.is_empty() {
            len += 1;
        }
        if !self.scope.is_empty() {
            len += 1;
        }
        if self.rule.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ApprovalResolve", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.decision.is_empty() {
            struct_ser.serialize_field("decision", &self.decision)?;
        }
        if !self.scope.is_empty() {
            struct_ser.serialize_field("scope", &self.scope)?;
        }
        if let Some(v) = self.rule.as_ref() {
            struct_ser.serialize_field("rule", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ApprovalResolve {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "decision",
            "scope",
            "rule",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Decision,
            Scope,
            Rule,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "decision" => Ok(GeneratedField::Decision),
                            "scope" => Ok(GeneratedField::Scope),
                            "rule" => Ok(GeneratedField::Rule),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ApprovalResolve;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ApprovalResolve")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ApprovalResolve, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut decision__ = None;
                let mut scope__ = None;
                let mut rule__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Decision => {
                            if decision__.is_some() {
                                return Err(serde::de::Error::duplicate_field("decision"));
                            }
                            decision__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Scope => {
                            if scope__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scope"));
                            }
                            scope__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Rule => {
                            if rule__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rule"));
                            }
                            rule__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ApprovalResolve {
                    id: id__.unwrap_or_default(),
                    decision: decision__.unwrap_or_default(),
                    scope: scope__.unwrap_or_default(),
                    rule: rule__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ApprovalResolve", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ApprovalResolved {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.approval.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ApprovalResolved", len)?;
        if let Some(v) = self.approval.as_ref() {
            struct_ser.serialize_field("approval", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ApprovalResolved {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "approval",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Approval,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "approval" => Ok(GeneratedField::Approval),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ApprovalResolved;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ApprovalResolved")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ApprovalResolved, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut approval__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Approval => {
                            if approval__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approval"));
                            }
                            approval__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ApprovalResolved {
                    approval: approval__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ApprovalResolved", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Approvals {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.approvals.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Approvals", len)?;
        if !self.approvals.is_empty() {
            struct_ser.serialize_field("approvals", &self.approvals)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Approvals {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "approvals",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Approvals,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "approvals" => Ok(GeneratedField::Approvals),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Approvals;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Approvals")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Approvals, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut approvals__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Approvals => {
                            if approvals__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvals"));
                            }
                            approvals__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Approvals {
                    approvals: approvals__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Approvals", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for BriefPosted {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.items.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.BriefPosted", len)?;
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.items.is_empty() {
            struct_ser.serialize_field("items", &self.items)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for BriefPosted {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "text",
            "items",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Text,
            Items,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "text" => Ok(GeneratedField::Text),
                            "items" => Ok(GeneratedField::Items),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = BriefPosted;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.BriefPosted")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<BriefPosted, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut text__ = None;
                let mut items__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Items => {
                            if items__.is_some() {
                                return Err(serde::de::Error::duplicate_field("items"));
                            }
                            items__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(BriefPosted {
                    text: text__.unwrap_or_default(),
                    items: items__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.BriefPosted", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CapabilityArg {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.r#type.is_empty() {
            len += 1;
        }
        if self.min != 0 {
            len += 1;
        }
        if self.max != 0 {
            len += 1;
        }
        if !self.r#enum.is_empty() {
            len += 1;
        }
        if !self.pattern.is_empty() {
            len += 1;
        }
        if self.optional {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CapabilityArg", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.r#type.is_empty() {
            struct_ser.serialize_field("type", &self.r#type)?;
        }
        if self.min != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("min", ToString::to_string(&self.min).as_str())?;
        }
        if self.max != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("max", ToString::to_string(&self.max).as_str())?;
        }
        if !self.r#enum.is_empty() {
            struct_ser.serialize_field("enum", &self.r#enum)?;
        }
        if !self.pattern.is_empty() {
            struct_ser.serialize_field("pattern", &self.pattern)?;
        }
        if self.optional {
            struct_ser.serialize_field("optional", &self.optional)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CapabilityArg {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "type",
            "min",
            "max",
            "enum",
            "pattern",
            "optional",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Type,
            Min,
            Max,
            Enum,
            Pattern,
            Optional,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "name" => Ok(GeneratedField::Name),
                            "type" => Ok(GeneratedField::Type),
                            "min" => Ok(GeneratedField::Min),
                            "max" => Ok(GeneratedField::Max),
                            "enum" => Ok(GeneratedField::Enum),
                            "pattern" => Ok(GeneratedField::Pattern),
                            "optional" => Ok(GeneratedField::Optional),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CapabilityArg;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CapabilityArg")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CapabilityArg, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut r#type__ = None;
                let mut min__ = None;
                let mut max__ = None;
                let mut r#enum__ = None;
                let mut pattern__ = None;
                let mut optional__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Type => {
                            if r#type__.is_some() {
                                return Err(serde::de::Error::duplicate_field("type"));
                            }
                            r#type__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Min => {
                            if min__.is_some() {
                                return Err(serde::de::Error::duplicate_field("min"));
                            }
                            min__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Max => {
                            if max__.is_some() {
                                return Err(serde::de::Error::duplicate_field("max"));
                            }
                            max__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Enum => {
                            if r#enum__.is_some() {
                                return Err(serde::de::Error::duplicate_field("enum"));
                            }
                            r#enum__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Pattern => {
                            if pattern__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pattern"));
                            }
                            pattern__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Optional => {
                            if optional__.is_some() {
                                return Err(serde::de::Error::duplicate_field("optional"));
                            }
                            optional__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CapabilityArg {
                    name: name__.unwrap_or_default(),
                    r#type: r#type__.unwrap_or_default(),
                    min: min__.unwrap_or_default(),
                    max: max__.unwrap_or_default(),
                    r#enum: r#enum__.unwrap_or_default(),
                    pattern: pattern__.unwrap_or_default(),
                    optional: optional__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CapabilityArg", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CapabilityCallInfo {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.thread_title.is_empty() {
            len += 1;
        }
        if !self.call.is_empty() {
            len += 1;
        }
        if !self.status.is_empty() {
            len += 1;
        }
        if self.rows != 0 {
            len += 1;
        }
        if self.at_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CapabilityCallInfo", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.thread_title.is_empty() {
            struct_ser.serialize_field("threadTitle", &self.thread_title)?;
        }
        if !self.call.is_empty() {
            struct_ser.serialize_field("call", &self.call)?;
        }
        if !self.status.is_empty() {
            struct_ser.serialize_field("status", &self.status)?;
        }
        if self.rows != 0 {
            struct_ser.serialize_field("rows", &self.rows)?;
        }
        if self.at_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("atMs", ToString::to_string(&self.at_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CapabilityCallInfo {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "thread",
            "thread_title",
            "threadTitle",
            "call",
            "status",
            "rows",
            "at_ms",
            "atMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Thread,
            ThreadTitle,
            Call,
            Status,
            Rows,
            AtMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "thread" => Ok(GeneratedField::Thread),
                            "threadTitle" | "thread_title" => Ok(GeneratedField::ThreadTitle),
                            "call" => Ok(GeneratedField::Call),
                            "status" => Ok(GeneratedField::Status),
                            "rows" => Ok(GeneratedField::Rows),
                            "atMs" | "at_ms" => Ok(GeneratedField::AtMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CapabilityCallInfo;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CapabilityCallInfo")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CapabilityCallInfo, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut thread__ = None;
                let mut thread_title__ = None;
                let mut call__ = None;
                let mut status__ = None;
                let mut rows__ = None;
                let mut at_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ThreadTitle => {
                            if thread_title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadTitle"));
                            }
                            thread_title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Call => {
                            if call__.is_some() {
                                return Err(serde::de::Error::duplicate_field("call"));
                            }
                            call__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Status => {
                            if status__.is_some() {
                                return Err(serde::de::Error::duplicate_field("status"));
                            }
                            status__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Rows => {
                            if rows__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rows"));
                            }
                            rows__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::AtMs => {
                            if at_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("atMs"));
                            }
                            at_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(CapabilityCallInfo {
                    id: id__.unwrap_or_default(),
                    thread: thread__.unwrap_or_default(),
                    thread_title: thread_title__.unwrap_or_default(),
                    call: call__.unwrap_or_default(),
                    status: status__.unwrap_or_default(),
                    rows: rows__.unwrap_or_default(),
                    at_ms: at_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CapabilityCallInfo", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CapabilityCommand {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.description.is_empty() {
            len += 1;
        }
        if !self.args.is_empty() {
            len += 1;
        }
        if !self.returns.is_empty() {
            len += 1;
        }
        if self.write {
            len += 1;
        }
        if !self.argv.is_empty() {
            len += 1;
        }
        if !self.secrets.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CapabilityCommand", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.description.is_empty() {
            struct_ser.serialize_field("description", &self.description)?;
        }
        if !self.args.is_empty() {
            struct_ser.serialize_field("args", &self.args)?;
        }
        if !self.returns.is_empty() {
            struct_ser.serialize_field("returns", &self.returns)?;
        }
        if self.write {
            struct_ser.serialize_field("write", &self.write)?;
        }
        if !self.argv.is_empty() {
            struct_ser.serialize_field("argv", &self.argv)?;
        }
        if !self.secrets.is_empty() {
            struct_ser.serialize_field("secrets", &self.secrets)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CapabilityCommand {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "description",
            "args",
            "returns",
            "write",
            "argv",
            "secrets",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Description,
            Args,
            Returns,
            Write,
            Argv,
            Secrets,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "name" => Ok(GeneratedField::Name),
                            "description" => Ok(GeneratedField::Description),
                            "args" => Ok(GeneratedField::Args),
                            "returns" => Ok(GeneratedField::Returns),
                            "write" => Ok(GeneratedField::Write),
                            "argv" => Ok(GeneratedField::Argv),
                            "secrets" => Ok(GeneratedField::Secrets),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CapabilityCommand;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CapabilityCommand")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CapabilityCommand, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut description__ = None;
                let mut args__ = None;
                let mut returns__ = None;
                let mut write__ = None;
                let mut argv__ = None;
                let mut secrets__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Description => {
                            if description__.is_some() {
                                return Err(serde::de::Error::duplicate_field("description"));
                            }
                            description__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Args => {
                            if args__.is_some() {
                                return Err(serde::de::Error::duplicate_field("args"));
                            }
                            args__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Returns => {
                            if returns__.is_some() {
                                return Err(serde::de::Error::duplicate_field("returns"));
                            }
                            returns__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Write => {
                            if write__.is_some() {
                                return Err(serde::de::Error::duplicate_field("write"));
                            }
                            write__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Argv => {
                            if argv__.is_some() {
                                return Err(serde::de::Error::duplicate_field("argv"));
                            }
                            argv__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Secrets => {
                            if secrets__.is_some() {
                                return Err(serde::de::Error::duplicate_field("secrets"));
                            }
                            secrets__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CapabilityCommand {
                    name: name__.unwrap_or_default(),
                    description: description__.unwrap_or_default(),
                    args: args__.unwrap_or_default(),
                    returns: returns__.unwrap_or_default(),
                    write: write__.unwrap_or_default(),
                    argv: argv__.unwrap_or_default(),
                    secrets: secrets__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CapabilityCommand", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CapabilityResult {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.call.is_empty() {
            len += 1;
        }
        if self.exit != 0 {
            len += 1;
        }
        if !self.rows.is_empty() {
            len += 1;
        }
        if self.truncated {
            len += 1;
        }
        if !self.error.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CapabilityResult", len)?;
        if !self.call.is_empty() {
            struct_ser.serialize_field("call", &self.call)?;
        }
        if self.exit != 0 {
            struct_ser.serialize_field("exit", &self.exit)?;
        }
        if !self.rows.is_empty() {
            struct_ser.serialize_field("rows", &self.rows)?;
        }
        if self.truncated {
            struct_ser.serialize_field("truncated", &self.truncated)?;
        }
        if !self.error.is_empty() {
            struct_ser.serialize_field("error", &self.error)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CapabilityResult {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "call",
            "exit",
            "rows",
            "truncated",
            "error",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Call,
            Exit,
            Rows,
            Truncated,
            Error,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "call" => Ok(GeneratedField::Call),
                            "exit" => Ok(GeneratedField::Exit),
                            "rows" => Ok(GeneratedField::Rows),
                            "truncated" => Ok(GeneratedField::Truncated),
                            "error" => Ok(GeneratedField::Error),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CapabilityResult;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CapabilityResult")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CapabilityResult, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut call__ = None;
                let mut exit__ = None;
                let mut rows__ = None;
                let mut truncated__ = None;
                let mut error__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Call => {
                            if call__.is_some() {
                                return Err(serde::de::Error::duplicate_field("call"));
                            }
                            call__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Exit => {
                            if exit__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exit"));
                            }
                            exit__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Rows => {
                            if rows__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rows"));
                            }
                            rows__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Truncated => {
                            if truncated__.is_some() {
                                return Err(serde::de::Error::duplicate_field("truncated"));
                            }
                            truncated__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Error => {
                            if error__.is_some() {
                                return Err(serde::de::Error::duplicate_field("error"));
                            }
                            error__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CapabilityResult {
                    call: call__.unwrap_or_default(),
                    exit: exit__.unwrap_or_default(),
                    rows: rows__.unwrap_or_default(),
                    truncated: truncated__.unwrap_or_default(),
                    error: error__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CapabilityResult", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CapabilityRun {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.call.is_empty() {
            len += 1;
        }
        if !self.command.is_empty() {
            len += 1;
        }
        if !self.args.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CapabilityRun", len)?;
        if !self.call.is_empty() {
            struct_ser.serialize_field("call", &self.call)?;
        }
        if !self.command.is_empty() {
            struct_ser.serialize_field("command", &self.command)?;
        }
        if !self.args.is_empty() {
            struct_ser.serialize_field("args", &self.args)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CapabilityRun {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "call",
            "command",
            "args",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Call,
            Command,
            Args,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "call" => Ok(GeneratedField::Call),
                            "command" => Ok(GeneratedField::Command),
                            "args" => Ok(GeneratedField::Args),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CapabilityRun;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CapabilityRun")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CapabilityRun, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut call__ = None;
                let mut command__ = None;
                let mut args__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Call => {
                            if call__.is_some() {
                                return Err(serde::de::Error::duplicate_field("call"));
                            }
                            call__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Command => {
                            if command__.is_some() {
                                return Err(serde::de::Error::duplicate_field("command"));
                            }
                            command__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Args => {
                            if args__.is_some() {
                                return Err(serde::de::Error::duplicate_field("args"));
                            }
                            args__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                    }
                }
                Ok(CapabilityRun {
                    call: call__.unwrap_or_default(),
                    command: command__.unwrap_or_default(),
                    args: args__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CapabilityRun", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Challenge {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.nonce.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Challenge", len)?;
        if !self.nonce.is_empty() {
            struct_ser.serialize_field("nonce", &self.nonce)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Challenge {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "nonce",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Nonce,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "nonce" => Ok(GeneratedField::Nonce),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Challenge;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Challenge")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Challenge, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut nonce__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Nonce => {
                            if nonce__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nonce"));
                            }
                            nonce__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Challenge {
                    nonce: nonce__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Challenge", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ChatMessage {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.author.is_empty() {
            len += 1;
        }
        if !self.author_name.is_empty() {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.thread_refs.is_empty() {
            len += 1;
        }
        if !self.approval_refs.is_empty() {
            len += 1;
        }
        if !self.outputs.is_empty() {
            len += 1;
        }
        if self.append {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ChatMessage", len)?;
        if !self.author.is_empty() {
            struct_ser.serialize_field("author", &self.author)?;
        }
        if !self.author_name.is_empty() {
            struct_ser.serialize_field("authorName", &self.author_name)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.thread_refs.is_empty() {
            struct_ser.serialize_field("threadRefs", &self.thread_refs)?;
        }
        if !self.approval_refs.is_empty() {
            struct_ser.serialize_field("approvalRefs", &self.approval_refs)?;
        }
        if !self.outputs.is_empty() {
            struct_ser.serialize_field("outputs", &self.outputs)?;
        }
        if self.append {
            struct_ser.serialize_field("append", &self.append)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ChatMessage {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "author",
            "author_name",
            "authorName",
            "text",
            "thread_refs",
            "threadRefs",
            "approval_refs",
            "approvalRefs",
            "outputs",
            "append",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Author,
            AuthorName,
            Text,
            ThreadRefs,
            ApprovalRefs,
            Outputs,
            Append,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "author" => Ok(GeneratedField::Author),
                            "authorName" | "author_name" => Ok(GeneratedField::AuthorName),
                            "text" => Ok(GeneratedField::Text),
                            "threadRefs" | "thread_refs" => Ok(GeneratedField::ThreadRefs),
                            "approvalRefs" | "approval_refs" => Ok(GeneratedField::ApprovalRefs),
                            "outputs" => Ok(GeneratedField::Outputs),
                            "append" => Ok(GeneratedField::Append),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ChatMessage;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ChatMessage")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ChatMessage, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut author__ = None;
                let mut author_name__ = None;
                let mut text__ = None;
                let mut thread_refs__ = None;
                let mut approval_refs__ = None;
                let mut outputs__ = None;
                let mut append__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Author => {
                            if author__.is_some() {
                                return Err(serde::de::Error::duplicate_field("author"));
                            }
                            author__ = Some(map_.next_value()?);
                        }
                        GeneratedField::AuthorName => {
                            if author_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("authorName"));
                            }
                            author_name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ThreadRefs => {
                            if thread_refs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadRefs"));
                            }
                            thread_refs__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ApprovalRefs => {
                            if approval_refs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalRefs"));
                            }
                            approval_refs__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Outputs => {
                            if outputs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputs"));
                            }
                            outputs__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Append => {
                            if append__.is_some() {
                                return Err(serde::de::Error::duplicate_field("append"));
                            }
                            append__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ChatMessage {
                    author: author__.unwrap_or_default(),
                    author_name: author_name__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                    thread_refs: thread_refs__.unwrap_or_default(),
                    approval_refs: approval_refs__.unwrap_or_default(),
                    outputs: outputs__.unwrap_or_default(),
                    append: append__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ChatMessage", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ChatSend {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.project.is_empty() {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ChatSend", len)?;
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ChatSend {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "project",
            "text",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Project,
            Text,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "project" => Ok(GeneratedField::Project),
                            "text" => Ok(GeneratedField::Text),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ChatSend;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ChatSend")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ChatSend, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut project__ = None;
                let mut text__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ChatSend {
                    project: project__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ChatSend", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ChecklistStep {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.state.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ChecklistStep", len)?;
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ChecklistStep {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "text",
            "state",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Text,
            State,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "text" => Ok(GeneratedField::Text),
                            "state" => Ok(GeneratedField::State),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ChecklistStep;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ChecklistStep")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ChecklistStep, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut text__ = None;
                let mut state__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ChecklistStep {
                    text: text__.unwrap_or_default(),
                    state: state__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ChecklistStep", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Checkpoint {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.meta_json.is_empty() {
            len += 1;
        }
        if self.size != 0 {
            len += 1;
        }
        if !self.from_machine.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Checkpoint", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.meta_json.is_empty() {
            struct_ser.serialize_field("metaJson", &self.meta_json)?;
        }
        if self.size != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("size", ToString::to_string(&self.size).as_str())?;
        }
        if !self.from_machine.is_empty() {
            struct_ser.serialize_field("fromMachine", &self.from_machine)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Checkpoint {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "meta_json",
            "metaJson",
            "size",
            "from_machine",
            "fromMachine",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            MetaJson,
            Size,
            FromMachine,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "metaJson" | "meta_json" => Ok(GeneratedField::MetaJson),
                            "size" => Ok(GeneratedField::Size),
                            "fromMachine" | "from_machine" => Ok(GeneratedField::FromMachine),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Checkpoint;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Checkpoint")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Checkpoint, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut meta_json__ = None;
                let mut size__ = None;
                let mut from_machine__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MetaJson => {
                            if meta_json__.is_some() {
                                return Err(serde::de::Error::duplicate_field("metaJson"));
                            }
                            meta_json__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Size => {
                            if size__.is_some() {
                                return Err(serde::de::Error::duplicate_field("size"));
                            }
                            size__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::FromMachine => {
                            if from_machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("fromMachine"));
                            }
                            from_machine__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Checkpoint {
                    id: id__.unwrap_or_default(),
                    meta_json: meta_json__.unwrap_or_default(),
                    size: size__.unwrap_or_default(),
                    from_machine: from_machine__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Checkpoint", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ClaudeSetup {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.code.is_empty() {
            len += 1;
        }
        if self.stop {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ClaudeSetup", len)?;
        if !self.code.is_empty() {
            struct_ser.serialize_field("code", &self.code)?;
        }
        if self.stop {
            struct_ser.serialize_field("stop", &self.stop)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ClaudeSetup {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "code",
            "stop",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Code,
            Stop,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "code" => Ok(GeneratedField::Code),
                            "stop" => Ok(GeneratedField::Stop),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ClaudeSetup;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ClaudeSetup")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ClaudeSetup, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut code__ = None;
                let mut stop__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Code => {
                            if code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("code"));
                            }
                            code__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Stop => {
                            if stop__.is_some() {
                                return Err(serde::de::Error::duplicate_field("stop"));
                            }
                            stop__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ClaudeSetup {
                    code: code__.unwrap_or_default(),
                    stop: stop__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ClaudeSetup", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ComputerChanged {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.machine.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ComputerChanged", len)?;
        if let Some(v) = self.machine.as_ref() {
            struct_ser.serialize_field("machine", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ComputerChanged {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "machine",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Machine,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "machine" => Ok(GeneratedField::Machine),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ComputerChanged;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ComputerChanged")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ComputerChanged, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut machine__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ComputerChanged {
                    machine: machine__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ComputerChanged", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Content {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.r#type.is_empty() {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.stream.is_empty() {
            len += 1;
        }
        if !self.path.is_empty() {
            len += 1;
        }
        if !self.blob.is_empty() {
            len += 1;
        }
        if !self.diff.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Content", len)?;
        if !self.r#type.is_empty() {
            struct_ser.serialize_field("type", &self.r#type)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.stream.is_empty() {
            struct_ser.serialize_field("stream", &self.stream)?;
        }
        if !self.path.is_empty() {
            struct_ser.serialize_field("path", &self.path)?;
        }
        if !self.blob.is_empty() {
            struct_ser.serialize_field("blob", &self.blob)?;
        }
        if !self.diff.is_empty() {
            struct_ser.serialize_field("diff", &self.diff)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Content {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "type",
            "text",
            "stream",
            "path",
            "blob",
            "diff",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Type,
            Text,
            Stream,
            Path,
            Blob,
            Diff,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "type" => Ok(GeneratedField::Type),
                            "text" => Ok(GeneratedField::Text),
                            "stream" => Ok(GeneratedField::Stream),
                            "path" => Ok(GeneratedField::Path),
                            "blob" => Ok(GeneratedField::Blob),
                            "diff" => Ok(GeneratedField::Diff),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Content;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Content")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Content, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut r#type__ = None;
                let mut text__ = None;
                let mut stream__ = None;
                let mut path__ = None;
                let mut blob__ = None;
                let mut diff__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Type => {
                            if r#type__.is_some() {
                                return Err(serde::de::Error::duplicate_field("type"));
                            }
                            r#type__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Stream => {
                            if stream__.is_some() {
                                return Err(serde::de::Error::duplicate_field("stream"));
                            }
                            stream__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Path => {
                            if path__.is_some() {
                                return Err(serde::de::Error::duplicate_field("path"));
                            }
                            path__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Blob => {
                            if blob__.is_some() {
                                return Err(serde::de::Error::duplicate_field("blob"));
                            }
                            blob__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Diff => {
                            if diff__.is_some() {
                                return Err(serde::de::Error::duplicate_field("diff"));
                            }
                            diff__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Content {
                    r#type: r#type__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                    stream: stream__.unwrap_or_default(),
                    path: path__.unwrap_or_default(),
                    blob: blob__.unwrap_or_default(),
                    diff: diff__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Content", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CoordEvents {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.wake.is_empty() {
            len += 1;
        }
        if !self.events.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CoordEvents", len)?;
        if !self.wake.is_empty() {
            struct_ser.serialize_field("wake", &self.wake)?;
        }
        if !self.events.is_empty() {
            struct_ser.serialize_field("events", &self.events)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CoordEvents {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "wake",
            "events",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Wake,
            Events,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "wake" => Ok(GeneratedField::Wake),
                            "events" => Ok(GeneratedField::Events),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CoordEvents;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CoordEvents")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CoordEvents, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut wake__ = None;
                let mut events__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Wake => {
                            if wake__.is_some() {
                                return Err(serde::de::Error::duplicate_field("wake"));
                            }
                            wake__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Events => {
                            if events__.is_some() {
                                return Err(serde::de::Error::duplicate_field("events"));
                            }
                            events__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CoordEvents {
                    wake: wake__.unwrap_or_default(),
                    events: events__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CoordEvents", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CoordHello {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.token.is_empty() {
            len += 1;
        }
        if !self.version.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CoordHello", len)?;
        if !self.token.is_empty() {
            struct_ser.serialize_field("token", &self.token)?;
        }
        if !self.version.is_empty() {
            struct_ser.serialize_field("version", &self.version)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CoordHello {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "token",
            "version",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Token,
            Version,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "token" => Ok(GeneratedField::Token),
                            "version" => Ok(GeneratedField::Version),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CoordHello;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CoordHello")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CoordHello, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut token__ = None;
                let mut version__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Token => {
                            if token__.is_some() {
                                return Err(serde::de::Error::duplicate_field("token"));
                            }
                            token__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Version => {
                            if version__.is_some() {
                                return Err(serde::de::Error::duplicate_field("version"));
                            }
                            version__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CoordHello {
                    token: token__.unwrap_or_default(),
                    version: version__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CoordHello", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CoordToolCall {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.wake.is_empty() {
            len += 1;
        }
        if !self.project.is_empty() {
            len += 1;
        }
        if !self.tool.is_empty() {
            len += 1;
        }
        if !self.args_json.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CoordToolCall", len)?;
        if !self.wake.is_empty() {
            struct_ser.serialize_field("wake", &self.wake)?;
        }
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if !self.tool.is_empty() {
            struct_ser.serialize_field("tool", &self.tool)?;
        }
        if !self.args_json.is_empty() {
            struct_ser.serialize_field("argsJson", &self.args_json)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CoordToolCall {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "wake",
            "project",
            "tool",
            "args_json",
            "argsJson",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Wake,
            Project,
            Tool,
            ArgsJson,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "wake" => Ok(GeneratedField::Wake),
                            "project" => Ok(GeneratedField::Project),
                            "tool" => Ok(GeneratedField::Tool),
                            "argsJson" | "args_json" => Ok(GeneratedField::ArgsJson),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CoordToolCall;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CoordToolCall")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CoordToolCall, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut wake__ = None;
                let mut project__ = None;
                let mut tool__ = None;
                let mut args_json__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Wake => {
                            if wake__.is_some() {
                                return Err(serde::de::Error::duplicate_field("wake"));
                            }
                            wake__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Tool => {
                            if tool__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tool"));
                            }
                            tool__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ArgsJson => {
                            if args_json__.is_some() {
                                return Err(serde::de::Error::duplicate_field("argsJson"));
                            }
                            args_json__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CoordToolCall {
                    wake: wake__.unwrap_or_default(),
                    project: project__.unwrap_or_default(),
                    tool: tool__.unwrap_or_default(),
                    args_json: args_json__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CoordToolCall", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CoordToolResult {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.result_json.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CoordToolResult", len)?;
        if !self.result_json.is_empty() {
            struct_ser.serialize_field("resultJson", &self.result_json)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CoordToolResult {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "result_json",
            "resultJson",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            ResultJson,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "resultJson" | "result_json" => Ok(GeneratedField::ResultJson),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CoordToolResult;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CoordToolResult")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CoordToolResult, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut result_json__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::ResultJson => {
                            if result_json__.is_some() {
                                return Err(serde::de::Error::duplicate_field("resultJson"));
                            }
                            result_json__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CoordToolResult {
                    result_json: result_json__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CoordToolResult", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CoordinatorHost {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        if !self.login.is_empty() {
            len += 1;
        }
        if self.no_login {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CoordinatorHost", len)?;
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        if !self.login.is_empty() {
            struct_ser.serialize_field("login", &self.login)?;
        }
        if self.no_login {
            struct_ser.serialize_field("noLogin", &self.no_login)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CoordinatorHost {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "harness",
            "model",
            "login",
            "no_login",
            "noLogin",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Harness,
            Model,
            Login,
            NoLogin,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "harness" => Ok(GeneratedField::Harness),
                            "model" => Ok(GeneratedField::Model),
                            "login" => Ok(GeneratedField::Login),
                            "noLogin" | "no_login" => Ok(GeneratedField::NoLogin),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CoordinatorHost;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CoordinatorHost")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CoordinatorHost, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut harness__ = None;
                let mut model__ = None;
                let mut login__ = None;
                let mut no_login__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Login => {
                            if login__.is_some() {
                                return Err(serde::de::Error::duplicate_field("login"));
                            }
                            login__ = Some(map_.next_value()?);
                        }
                        GeneratedField::NoLogin => {
                            if no_login__.is_some() {
                                return Err(serde::de::Error::duplicate_field("noLogin"));
                            }
                            no_login__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CoordinatorHost {
                    harness: harness__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                    login: login__.unwrap_or_default(),
                    no_login: no_login__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CoordinatorHost", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CredentialInfo {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.provider.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if self.updated_ms != 0 {
            len += 1;
        }
        if !self.machines.is_empty() {
            len += 1;
        }
        if !self.agents.is_empty() {
            len += 1;
        }
        if self.lease_s != 0 {
            len += 1;
        }
        if self.ask_each_time {
            len += 1;
        }
        if !self.leases.is_empty() {
            len += 1;
        }
        if !self.hint.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CredentialInfo", len)?;
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.provider.is_empty() {
            struct_ser.serialize_field("provider", &self.provider)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if self.updated_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("updatedMs", ToString::to_string(&self.updated_ms).as_str())?;
        }
        if !self.machines.is_empty() {
            struct_ser.serialize_field("machines", &self.machines)?;
        }
        if !self.agents.is_empty() {
            struct_ser.serialize_field("agents", &self.agents)?;
        }
        if self.lease_s != 0 {
            struct_ser.serialize_field("leaseS", &self.lease_s)?;
        }
        if self.ask_each_time {
            struct_ser.serialize_field("askEachTime", &self.ask_each_time)?;
        }
        if !self.leases.is_empty() {
            struct_ser.serialize_field("leases", &self.leases)?;
        }
        if !self.hint.is_empty() {
            struct_ser.serialize_field("hint", &self.hint)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CredentialInfo {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "kind",
            "name",
            "env",
            "provider",
            "expires_ms",
            "expiresMs",
            "updated_ms",
            "updatedMs",
            "machines",
            "agents",
            "lease_s",
            "leaseS",
            "ask_each_time",
            "askEachTime",
            "leases",
            "hint",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Kind,
            Name,
            Env,
            Provider,
            ExpiresMs,
            UpdatedMs,
            Machines,
            Agents,
            LeaseS,
            AskEachTime,
            Leases,
            Hint,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "kind" => Ok(GeneratedField::Kind),
                            "name" => Ok(GeneratedField::Name),
                            "env" => Ok(GeneratedField::Env),
                            "provider" => Ok(GeneratedField::Provider),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "updatedMs" | "updated_ms" => Ok(GeneratedField::UpdatedMs),
                            "machines" => Ok(GeneratedField::Machines),
                            "agents" => Ok(GeneratedField::Agents),
                            "leaseS" | "lease_s" => Ok(GeneratedField::LeaseS),
                            "askEachTime" | "ask_each_time" => Ok(GeneratedField::AskEachTime),
                            "leases" => Ok(GeneratedField::Leases),
                            "hint" => Ok(GeneratedField::Hint),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CredentialInfo;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CredentialInfo")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CredentialInfo, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut kind__ = None;
                let mut name__ = None;
                let mut env__ = None;
                let mut provider__ = None;
                let mut expires_ms__ = None;
                let mut updated_ms__ = None;
                let mut machines__ = None;
                let mut agents__ = None;
                let mut lease_s__ = None;
                let mut ask_each_time__ = None;
                let mut leases__ = None;
                let mut hint__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Provider => {
                            if provider__.is_some() {
                                return Err(serde::de::Error::duplicate_field("provider"));
                            }
                            provider__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::UpdatedMs => {
                            if updated_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("updatedMs"));
                            }
                            updated_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Machines => {
                            if machines__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            machines__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Agents => {
                            if agents__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agents"));
                            }
                            agents__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LeaseS => {
                            if lease_s__.is_some() {
                                return Err(serde::de::Error::duplicate_field("leaseS"));
                            }
                            lease_s__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::AskEachTime => {
                            if ask_each_time__.is_some() {
                                return Err(serde::de::Error::duplicate_field("askEachTime"));
                            }
                            ask_each_time__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Leases => {
                            if leases__.is_some() {
                                return Err(serde::de::Error::duplicate_field("leases"));
                            }
                            leases__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Hint => {
                            if hint__.is_some() {
                                return Err(serde::de::Error::duplicate_field("hint"));
                            }
                            hint__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CredentialInfo {
                    kind: kind__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    provider: provider__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    updated_ms: updated_ms__.unwrap_or_default(),
                    machines: machines__.unwrap_or_default(),
                    agents: agents__.unwrap_or_default(),
                    lease_s: lease_s__.unwrap_or_default(),
                    ask_each_time: ask_each_time__.unwrap_or_default(),
                    leases: leases__.unwrap_or_default(),
                    hint: hint__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CredentialInfo", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CredentialList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.CredentialList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CredentialList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CredentialList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CredentialList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CredentialList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(CredentialList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CredentialList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CredentialRevoke {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if self.delete {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CredentialRevoke", len)?;
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if self.delete {
            struct_ser.serialize_field("delete", &self.delete)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CredentialRevoke {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "kind",
            "name",
            "env",
            "delete",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Kind,
            Name,
            Env,
            Delete,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "kind" => Ok(GeneratedField::Kind),
                            "name" => Ok(GeneratedField::Name),
                            "env" => Ok(GeneratedField::Env),
                            "delete" => Ok(GeneratedField::Delete),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CredentialRevoke;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CredentialRevoke")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CredentialRevoke, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut kind__ = None;
                let mut name__ = None;
                let mut env__ = None;
                let mut delete__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Delete => {
                            if delete__.is_some() {
                                return Err(serde::de::Error::duplicate_field("delete"));
                            }
                            delete__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CredentialRevoke {
                    kind: kind__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    delete: delete__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CredentialRevoke", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CredentialSet {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.provider.is_empty() {
            len += 1;
        }
        if !self.value.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if !self.machines.is_empty() {
            len += 1;
        }
        if !self.agents.is_empty() {
            len += 1;
        }
        if self.lease_s != 0 {
            len += 1;
        }
        if self.ask_each_time {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CredentialSet", len)?;
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.provider.is_empty() {
            struct_ser.serialize_field("provider", &self.provider)?;
        }
        if !self.value.is_empty() {
            struct_ser.serialize_field("value", &self.value)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if !self.machines.is_empty() {
            struct_ser.serialize_field("machines", &self.machines)?;
        }
        if !self.agents.is_empty() {
            struct_ser.serialize_field("agents", &self.agents)?;
        }
        if self.lease_s != 0 {
            struct_ser.serialize_field("leaseS", &self.lease_s)?;
        }
        if self.ask_each_time {
            struct_ser.serialize_field("askEachTime", &self.ask_each_time)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CredentialSet {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "kind",
            "name",
            "env",
            "provider",
            "value",
            "expires_ms",
            "expiresMs",
            "machines",
            "agents",
            "lease_s",
            "leaseS",
            "ask_each_time",
            "askEachTime",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Kind,
            Name,
            Env,
            Provider,
            Value,
            ExpiresMs,
            Machines,
            Agents,
            LeaseS,
            AskEachTime,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "kind" => Ok(GeneratedField::Kind),
                            "name" => Ok(GeneratedField::Name),
                            "env" => Ok(GeneratedField::Env),
                            "provider" => Ok(GeneratedField::Provider),
                            "value" => Ok(GeneratedField::Value),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "machines" => Ok(GeneratedField::Machines),
                            "agents" => Ok(GeneratedField::Agents),
                            "leaseS" | "lease_s" => Ok(GeneratedField::LeaseS),
                            "askEachTime" | "ask_each_time" => Ok(GeneratedField::AskEachTime),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CredentialSet;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CredentialSet")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CredentialSet, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut kind__ = None;
                let mut name__ = None;
                let mut env__ = None;
                let mut provider__ = None;
                let mut value__ = None;
                let mut expires_ms__ = None;
                let mut machines__ = None;
                let mut agents__ = None;
                let mut lease_s__ = None;
                let mut ask_each_time__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Provider => {
                            if provider__.is_some() {
                                return Err(serde::de::Error::duplicate_field("provider"));
                            }
                            provider__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Value => {
                            if value__.is_some() {
                                return Err(serde::de::Error::duplicate_field("value"));
                            }
                            value__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Machines => {
                            if machines__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            machines__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Agents => {
                            if agents__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agents"));
                            }
                            agents__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LeaseS => {
                            if lease_s__.is_some() {
                                return Err(serde::de::Error::duplicate_field("leaseS"));
                            }
                            lease_s__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::AskEachTime => {
                            if ask_each_time__.is_some() {
                                return Err(serde::de::Error::duplicate_field("askEachTime"));
                            }
                            ask_each_time__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CredentialSet {
                    kind: kind__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    provider: provider__.unwrap_or_default(),
                    value: value__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    machines: machines__.unwrap_or_default(),
                    agents: agents__.unwrap_or_default(),
                    lease_s: lease_s__.unwrap_or_default(),
                    ask_each_time: ask_each_time__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CredentialSet", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Credentials {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.credentials.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Credentials", len)?;
        if !self.credentials.is_empty() {
            struct_ser.serialize_field("credentials", &self.credentials)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Credentials {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "credentials",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Credentials,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "credentials" => Ok(GeneratedField::Credentials),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Credentials;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Credentials")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Credentials, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut credentials__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Credentials => {
                            if credentials__.is_some() {
                                return Err(serde::de::Error::duplicate_field("credentials"));
                            }
                            credentials__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Credentials {
                    credentials: credentials__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Credentials", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for CuStep {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.action.is_empty() {
            len += 1;
        }
        if self.x != 0 {
            len += 1;
        }
        if self.y != 0 {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.screenshot_blob.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.CuStep", len)?;
        if !self.action.is_empty() {
            struct_ser.serialize_field("action", &self.action)?;
        }
        if self.x != 0 {
            struct_ser.serialize_field("x", &self.x)?;
        }
        if self.y != 0 {
            struct_ser.serialize_field("y", &self.y)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.screenshot_blob.is_empty() {
            struct_ser.serialize_field("screenshotBlob", &self.screenshot_blob)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for CuStep {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "action",
            "x",
            "y",
            "text",
            "screenshot_blob",
            "screenshotBlob",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Action,
            X,
            Y,
            Text,
            ScreenshotBlob,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "action" => Ok(GeneratedField::Action),
                            "x" => Ok(GeneratedField::X),
                            "y" => Ok(GeneratedField::Y),
                            "text" => Ok(GeneratedField::Text),
                            "screenshotBlob" | "screenshot_blob" => Ok(GeneratedField::ScreenshotBlob),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = CuStep;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.CuStep")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<CuStep, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut action__ = None;
                let mut x__ = None;
                let mut y__ = None;
                let mut text__ = None;
                let mut screenshot_blob__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Action => {
                            if action__.is_some() {
                                return Err(serde::de::Error::duplicate_field("action"));
                            }
                            action__ = Some(map_.next_value()?);
                        }
                        GeneratedField::X => {
                            if x__.is_some() {
                                return Err(serde::de::Error::duplicate_field("x"));
                            }
                            x__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Y => {
                            if y__.is_some() {
                                return Err(serde::de::Error::duplicate_field("y"));
                            }
                            y__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ScreenshotBlob => {
                            if screenshot_blob__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenshotBlob"));
                            }
                            screenshot_blob__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(CuStep {
                    action: action__.unwrap_or_default(),
                    x: x__.unwrap_or_default(),
                    y: y__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                    screenshot_blob: screenshot_blob__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.CuStep", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DaemonHello {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.signature.is_empty() {
            len += 1;
        }
        if !self.version.is_empty() {
            len += 1;
        }
        if self.facts.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.DaemonHello", len)?;
        if !self.signature.is_empty() {
            struct_ser.serialize_field("signature", &self.signature)?;
        }
        if !self.version.is_empty() {
            struct_ser.serialize_field("version", &self.version)?;
        }
        if let Some(v) = self.facts.as_ref() {
            struct_ser.serialize_field("facts", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DaemonHello {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "signature",
            "version",
            "facts",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Signature,
            Version,
            Facts,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "signature" => Ok(GeneratedField::Signature),
                            "version" => Ok(GeneratedField::Version),
                            "facts" => Ok(GeneratedField::Facts),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DaemonHello;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.DaemonHello")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DaemonHello, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut signature__ = None;
                let mut version__ = None;
                let mut facts__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Signature => {
                            if signature__.is_some() {
                                return Err(serde::de::Error::duplicate_field("signature"));
                            }
                            signature__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Version => {
                            if version__.is_some() {
                                return Err(serde::de::Error::duplicate_field("version"));
                            }
                            version__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Facts => {
                            if facts__.is_some() {
                                return Err(serde::de::Error::duplicate_field("facts"));
                            }
                            facts__ = map_.next_value()?;
                        }
                    }
                }
                Ok(DaemonHello {
                    signature: signature__.unwrap_or_default(),
                    version: version__.unwrap_or_default(),
                    facts: facts__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.DaemonHello", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DaemonUpdate {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.manifest.is_empty() {
            len += 1;
        }
        if !self.signature.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.DaemonUpdate", len)?;
        if !self.manifest.is_empty() {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("manifest", pbjson::private::base64::encode(&self.manifest).as_str())?;
        }
        if !self.signature.is_empty() {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("signature", pbjson::private::base64::encode(&self.signature).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DaemonUpdate {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "manifest",
            "signature",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Manifest,
            Signature,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "manifest" => Ok(GeneratedField::Manifest),
                            "signature" => Ok(GeneratedField::Signature),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DaemonUpdate;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.DaemonUpdate")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DaemonUpdate, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut manifest__ = None;
                let mut signature__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Manifest => {
                            if manifest__.is_some() {
                                return Err(serde::de::Error::duplicate_field("manifest"));
                            }
                            manifest__ = 
                                Some(map_.next_value::<::pbjson::private::BytesDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Signature => {
                            if signature__.is_some() {
                                return Err(serde::de::Error::duplicate_field("signature"));
                            }
                            signature__ = 
                                Some(map_.next_value::<::pbjson::private::BytesDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(DaemonUpdate {
                    manifest: manifest__.unwrap_or_default(),
                    signature: signature__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.DaemonUpdate", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Decision {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.question.is_empty() {
            len += 1;
        }
        if !self.options.is_empty() {
            len += 1;
        }
        if self.recommended != 0 {
            len += 1;
        }
        if self.chosen != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Decision", len)?;
        if !self.question.is_empty() {
            struct_ser.serialize_field("question", &self.question)?;
        }
        if !self.options.is_empty() {
            struct_ser.serialize_field("options", &self.options)?;
        }
        if self.recommended != 0 {
            struct_ser.serialize_field("recommended", &self.recommended)?;
        }
        if self.chosen != 0 {
            struct_ser.serialize_field("chosen", &self.chosen)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Decision {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "question",
            "options",
            "recommended",
            "chosen",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Question,
            Options,
            Recommended,
            Chosen,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "question" => Ok(GeneratedField::Question),
                            "options" => Ok(GeneratedField::Options),
                            "recommended" => Ok(GeneratedField::Recommended),
                            "chosen" => Ok(GeneratedField::Chosen),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Decision;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Decision")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Decision, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut question__ = None;
                let mut options__ = None;
                let mut recommended__ = None;
                let mut chosen__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Question => {
                            if question__.is_some() {
                                return Err(serde::de::Error::duplicate_field("question"));
                            }
                            question__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Options => {
                            if options__.is_some() {
                                return Err(serde::de::Error::duplicate_field("options"));
                            }
                            options__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Recommended => {
                            if recommended__.is_some() {
                                return Err(serde::de::Error::duplicate_field("recommended"));
                            }
                            recommended__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Chosen => {
                            if chosen__.is_some() {
                                return Err(serde::de::Error::duplicate_field("chosen"));
                            }
                            chosen__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(Decision {
                    question: question__.unwrap_or_default(),
                    options: options__.unwrap_or_default(),
                    recommended: recommended__.unwrap_or_default(),
                    chosen: chosen__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Decision", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DecisionAnswer {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.stream.is_empty() {
            len += 1;
        }
        if !self.id.is_empty() {
            len += 1;
        }
        if self.chosen != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.DecisionAnswer", len)?;
        if !self.stream.is_empty() {
            struct_ser.serialize_field("stream", &self.stream)?;
        }
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if self.chosen != 0 {
            struct_ser.serialize_field("chosen", &self.chosen)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DecisionAnswer {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "stream",
            "id",
            "chosen",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Stream,
            Id,
            Chosen,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "stream" => Ok(GeneratedField::Stream),
                            "id" => Ok(GeneratedField::Id),
                            "chosen" => Ok(GeneratedField::Chosen),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DecisionAnswer;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.DecisionAnswer")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DecisionAnswer, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut stream__ = None;
                let mut id__ = None;
                let mut chosen__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Stream => {
                            if stream__.is_some() {
                                return Err(serde::de::Error::duplicate_field("stream"));
                            }
                            stream__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Chosen => {
                            if chosen__.is_some() {
                                return Err(serde::de::Error::duplicate_field("chosen"));
                            }
                            chosen__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(DecisionAnswer {
                    stream: stream__.unwrap_or_default(),
                    id: id__.unwrap_or_default(),
                    chosen: chosen__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.DecisionAnswer", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DeviceRegister {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.token.is_empty() {
            len += 1;
        }
        if !self.platform.is_empty() {
            len += 1;
        }
        if !self.topic.is_empty() {
            len += 1;
        }
        if self.sandbox {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.DeviceRegister", len)?;
        if !self.token.is_empty() {
            struct_ser.serialize_field("token", &self.token)?;
        }
        if !self.platform.is_empty() {
            struct_ser.serialize_field("platform", &self.platform)?;
        }
        if !self.topic.is_empty() {
            struct_ser.serialize_field("topic", &self.topic)?;
        }
        if self.sandbox {
            struct_ser.serialize_field("sandbox", &self.sandbox)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DeviceRegister {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "token",
            "platform",
            "topic",
            "sandbox",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Token,
            Platform,
            Topic,
            Sandbox,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "token" => Ok(GeneratedField::Token),
                            "platform" => Ok(GeneratedField::Platform),
                            "topic" => Ok(GeneratedField::Topic),
                            "sandbox" => Ok(GeneratedField::Sandbox),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DeviceRegister;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.DeviceRegister")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DeviceRegister, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut token__ = None;
                let mut platform__ = None;
                let mut topic__ = None;
                let mut sandbox__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Token => {
                            if token__.is_some() {
                                return Err(serde::de::Error::duplicate_field("token"));
                            }
                            token__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Platform => {
                            if platform__.is_some() {
                                return Err(serde::de::Error::duplicate_field("platform"));
                            }
                            platform__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Topic => {
                            if topic__.is_some() {
                                return Err(serde::de::Error::duplicate_field("topic"));
                            }
                            topic__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Sandbox => {
                            if sandbox__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sandbox"));
                            }
                            sandbox__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(DeviceRegister {
                    token: token__.unwrap_or_default(),
                    platform: platform__.unwrap_or_default(),
                    topic: topic__.unwrap_or_default(),
                    sandbox: sandbox__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.DeviceRegister", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DeviceUnregister {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.token.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.DeviceUnregister", len)?;
        if !self.token.is_empty() {
            struct_ser.serialize_field("token", &self.token)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DeviceUnregister {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "token",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Token,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "token" => Ok(GeneratedField::Token),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DeviceUnregister;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.DeviceUnregister")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DeviceUnregister, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut token__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Token => {
                            if token__.is_some() {
                                return Err(serde::de::Error::duplicate_field("token"));
                            }
                            token__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(DeviceUnregister {
                    token: token__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.DeviceUnregister", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ErrorInfo {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.code.is_empty() {
            len += 1;
        }
        if !self.message.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ErrorInfo", len)?;
        if !self.code.is_empty() {
            struct_ser.serialize_field("code", &self.code)?;
        }
        if !self.message.is_empty() {
            struct_ser.serialize_field("message", &self.message)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ErrorInfo {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "code",
            "message",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Code,
            Message,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "code" => Ok(GeneratedField::Code),
                            "message" => Ok(GeneratedField::Message),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ErrorInfo;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ErrorInfo")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ErrorInfo, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut code__ = None;
                let mut message__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Code => {
                            if code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("code"));
                            }
                            code__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Message => {
                            if message__.is_some() {
                                return Err(serde::de::Error::duplicate_field("message"));
                            }
                            message__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ErrorInfo {
                    code: code__.unwrap_or_default(),
                    message: message__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ErrorInfo", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Event {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.kind.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Event", len)?;
        if let Some(v) = self.kind.as_ref() {
            match v {
                event::Kind::StreamEvent(v) => {
                    struct_ser.serialize_field("streamEvent", v)?;
                }
                event::Kind::ScreenFrame(v) => {
                    struct_ser.serialize_field("screenFrame", v)?;
                }
                event::Kind::Challenge(v) => {
                    struct_ser.serialize_field("challenge", v)?;
                }
                event::Kind::RunAssigned(v) => {
                    struct_ser.serialize_field("runAssigned", v)?;
                }
                event::Kind::RunInput(v) => {
                    struct_ser.serialize_field("runInput", v)?;
                }
                event::Kind::RunCancel(v) => {
                    struct_ser.serialize_field("runCancel", v)?;
                }
                event::Kind::RunSetModel(v) => {
                    struct_ser.serialize_field("runSetModel", v)?;
                }
                event::Kind::ScreenWatch(v) => {
                    struct_ser.serialize_field("screenWatch", v)?;
                }
                event::Kind::ScreenInput(v) => {
                    struct_ser.serialize_field("screenInput", v)?;
                }
                event::Kind::RunPushBranch(v) => {
                    struct_ser.serialize_field("runPushBranch", v)?;
                }
                event::Kind::CapabilityRun(v) => {
                    struct_ser.serialize_field("capabilityRun", v)?;
                }
                event::Kind::DaemonUpdate(v) => {
                    struct_ser.serialize_field("daemonUpdate", v)?;
                }
                event::Kind::Wake(v) => {
                    struct_ser.serialize_field("wake", v)?;
                }
                event::Kind::ClaudeSetup(v) => {
                    struct_ser.serialize_field("claudeSetup", v)?;
                }
            }
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Event {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "stream_event",
            "streamEvent",
            "screen_frame",
            "screenFrame",
            "challenge",
            "run_assigned",
            "runAssigned",
            "run_input",
            "runInput",
            "run_cancel",
            "runCancel",
            "run_set_model",
            "runSetModel",
            "screen_watch",
            "screenWatch",
            "screen_input",
            "screenInput",
            "run_push_branch",
            "runPushBranch",
            "capability_run",
            "capabilityRun",
            "daemon_update",
            "daemonUpdate",
            "wake",
            "claude_setup",
            "claudeSetup",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            StreamEvent,
            ScreenFrame,
            Challenge,
            RunAssigned,
            RunInput,
            RunCancel,
            RunSetModel,
            ScreenWatch,
            ScreenInput,
            RunPushBranch,
            CapabilityRun,
            DaemonUpdate,
            Wake,
            ClaudeSetup,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "streamEvent" | "stream_event" => Ok(GeneratedField::StreamEvent),
                            "screenFrame" | "screen_frame" => Ok(GeneratedField::ScreenFrame),
                            "challenge" => Ok(GeneratedField::Challenge),
                            "runAssigned" | "run_assigned" => Ok(GeneratedField::RunAssigned),
                            "runInput" | "run_input" => Ok(GeneratedField::RunInput),
                            "runCancel" | "run_cancel" => Ok(GeneratedField::RunCancel),
                            "runSetModel" | "run_set_model" => Ok(GeneratedField::RunSetModel),
                            "screenWatch" | "screen_watch" => Ok(GeneratedField::ScreenWatch),
                            "screenInput" | "screen_input" => Ok(GeneratedField::ScreenInput),
                            "runPushBranch" | "run_push_branch" => Ok(GeneratedField::RunPushBranch),
                            "capabilityRun" | "capability_run" => Ok(GeneratedField::CapabilityRun),
                            "daemonUpdate" | "daemon_update" => Ok(GeneratedField::DaemonUpdate),
                            "wake" => Ok(GeneratedField::Wake),
                            "claudeSetup" | "claude_setup" => Ok(GeneratedField::ClaudeSetup),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Event;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Event")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Event, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut kind__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::StreamEvent => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("streamEvent"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::StreamEvent)
;
                        }
                        GeneratedField::ScreenFrame => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenFrame"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::ScreenFrame)
;
                        }
                        GeneratedField::Challenge => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("challenge"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::Challenge)
;
                        }
                        GeneratedField::RunAssigned => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runAssigned"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::RunAssigned)
;
                        }
                        GeneratedField::RunInput => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runInput"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::RunInput)
;
                        }
                        GeneratedField::RunCancel => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runCancel"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::RunCancel)
;
                        }
                        GeneratedField::RunSetModel => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runSetModel"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::RunSetModel)
;
                        }
                        GeneratedField::ScreenWatch => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenWatch"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::ScreenWatch)
;
                        }
                        GeneratedField::ScreenInput => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenInput"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::ScreenInput)
;
                        }
                        GeneratedField::RunPushBranch => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runPushBranch"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::RunPushBranch)
;
                        }
                        GeneratedField::CapabilityRun => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("capabilityRun"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::CapabilityRun)
;
                        }
                        GeneratedField::DaemonUpdate => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("daemonUpdate"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::DaemonUpdate)
;
                        }
                        GeneratedField::Wake => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("wake"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::Wake)
;
                        }
                        GeneratedField::ClaudeSetup => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("claudeSetup"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(event::Kind::ClaudeSetup)
;
                        }
                    }
                }
                Ok(Event {
                    kind: kind__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Event", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Frame {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.kind.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Frame", len)?;
        if let Some(v) = self.kind.as_ref() {
            match v {
                frame::Kind::Req(v) => {
                    struct_ser.serialize_field("req", v)?;
                }
                frame::Kind::Res(v) => {
                    struct_ser.serialize_field("res", v)?;
                }
                frame::Kind::Event(v) => {
                    struct_ser.serialize_field("event", v)?;
                }
            }
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Frame {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "req",
            "res",
            "event",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Req,
            Res,
            Event,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "req" => Ok(GeneratedField::Req),
                            "res" => Ok(GeneratedField::Res),
                            "event" => Ok(GeneratedField::Event),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Frame;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Frame")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Frame, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut kind__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Req => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("req"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(frame::Kind::Req)
;
                        }
                        GeneratedField::Res => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("res"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(frame::Kind::Res)
;
                        }
                        GeneratedField::Event => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("event"));
                            }
                            kind__ = map_.next_value::<::std::option::Option<_>>()?.map(frame::Kind::Event)
;
                        }
                    }
                }
                Ok(Frame {
                    kind: kind__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Frame", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for GitCredential {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.username.is_empty() {
            len += 1;
        }
        if !self.password.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.GitCredential", len)?;
        if !self.username.is_empty() {
            struct_ser.serialize_field("username", &self.username)?;
        }
        if !self.password.is_empty() {
            struct_ser.serialize_field("password", &self.password)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for GitCredential {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "username",
            "password",
            "expires_ms",
            "expiresMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Username,
            Password,
            ExpiresMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "username" => Ok(GeneratedField::Username),
                            "password" => Ok(GeneratedField::Password),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = GitCredential;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.GitCredential")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<GitCredential, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut username__ = None;
                let mut password__ = None;
                let mut expires_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Username => {
                            if username__.is_some() {
                                return Err(serde::de::Error::duplicate_field("username"));
                            }
                            username__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Password => {
                            if password__.is_some() {
                                return Err(serde::de::Error::duplicate_field("password"));
                            }
                            password__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(GitCredential {
                    username: username__.unwrap_or_default(),
                    password: password__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.GitCredential", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for GitCredentialGet {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.protocol.is_empty() {
            len += 1;
        }
        if !self.host.is_empty() {
            len += 1;
        }
        if !self.path.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.GitCredentialGet", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.protocol.is_empty() {
            struct_ser.serialize_field("protocol", &self.protocol)?;
        }
        if !self.host.is_empty() {
            struct_ser.serialize_field("host", &self.host)?;
        }
        if !self.path.is_empty() {
            struct_ser.serialize_field("path", &self.path)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for GitCredentialGet {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "protocol",
            "host",
            "path",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Protocol,
            Host,
            Path,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "protocol" => Ok(GeneratedField::Protocol),
                            "host" => Ok(GeneratedField::Host),
                            "path" => Ok(GeneratedField::Path),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = GitCredentialGet;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.GitCredentialGet")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<GitCredentialGet, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut protocol__ = None;
                let mut host__ = None;
                let mut path__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Protocol => {
                            if protocol__.is_some() {
                                return Err(serde::de::Error::duplicate_field("protocol"));
                            }
                            protocol__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Host => {
                            if host__.is_some() {
                                return Err(serde::de::Error::duplicate_field("host"));
                            }
                            host__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Path => {
                            if path__.is_some() {
                                return Err(serde::de::Error::duplicate_field("path"));
                            }
                            path__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(GitCredentialGet {
                    run: run__.unwrap_or_default(),
                    protocol: protocol__.unwrap_or_default(),
                    host: host__.unwrap_or_default(),
                    path: path__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.GitCredentialGet", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Heartbeat {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.runs.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Heartbeat", len)?;
        if !self.runs.is_empty() {
            struct_ser.serialize_field("runs", &self.runs)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Heartbeat {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "runs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Runs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "runs" => Ok(GeneratedField::Runs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Heartbeat;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Heartbeat")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Heartbeat, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut runs__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Runs => {
                            if runs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runs"));
                            }
                            runs__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Heartbeat {
                    runs: runs__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Heartbeat", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for HelloResult {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.machine.is_some() {
            len += 1;
        }
        if !self.cert_pem.is_empty() {
            len += 1;
        }
        if self.heartbeat_s != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.HelloResult", len)?;
        if let Some(v) = self.machine.as_ref() {
            struct_ser.serialize_field("machine", v)?;
        }
        if !self.cert_pem.is_empty() {
            struct_ser.serialize_field("certPem", &self.cert_pem)?;
        }
        if self.heartbeat_s != 0 {
            struct_ser.serialize_field("heartbeatS", &self.heartbeat_s)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for HelloResult {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "machine",
            "cert_pem",
            "certPem",
            "heartbeat_s",
            "heartbeatS",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Machine,
            CertPem,
            HeartbeatS,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "machine" => Ok(GeneratedField::Machine),
                            "certPem" | "cert_pem" => Ok(GeneratedField::CertPem),
                            "heartbeatS" | "heartbeat_s" => Ok(GeneratedField::HeartbeatS),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = HelloResult;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.HelloResult")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<HelloResult, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut machine__ = None;
                let mut cert_pem__ = None;
                let mut heartbeat_s__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = map_.next_value()?;
                        }
                        GeneratedField::CertPem => {
                            if cert_pem__.is_some() {
                                return Err(serde::de::Error::duplicate_field("certPem"));
                            }
                            cert_pem__ = Some(map_.next_value()?);
                        }
                        GeneratedField::HeartbeatS => {
                            if heartbeat_s__.is_some() {
                                return Err(serde::de::Error::duplicate_field("heartbeatS"));
                            }
                            heartbeat_s__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(HelloResult {
                    machine: machine__,
                    cert_pem: cert_pem__.unwrap_or_default(),
                    heartbeat_s: heartbeat_s__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.HelloResult", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for HostChanged {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        if self.until_ms != 0 {
            len += 1;
        }
        if !self.reason.is_empty() {
            len += 1;
        }
        if !self.skipped_model.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.HostChanged", len)?;
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        if self.until_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("untilMs", ToString::to_string(&self.until_ms).as_str())?;
        }
        if !self.reason.is_empty() {
            struct_ser.serialize_field("reason", &self.reason)?;
        }
        if !self.skipped_model.is_empty() {
            struct_ser.serialize_field("skippedModel", &self.skipped_model)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for HostChanged {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "harness",
            "model",
            "until_ms",
            "untilMs",
            "reason",
            "skipped_model",
            "skippedModel",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Harness,
            Model,
            UntilMs,
            Reason,
            SkippedModel,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "harness" => Ok(GeneratedField::Harness),
                            "model" => Ok(GeneratedField::Model),
                            "untilMs" | "until_ms" => Ok(GeneratedField::UntilMs),
                            "reason" => Ok(GeneratedField::Reason),
                            "skippedModel" | "skipped_model" => Ok(GeneratedField::SkippedModel),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = HostChanged;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.HostChanged")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<HostChanged, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut harness__ = None;
                let mut model__ = None;
                let mut until_ms__ = None;
                let mut reason__ = None;
                let mut skipped_model__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                        GeneratedField::UntilMs => {
                            if until_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("untilMs"));
                            }
                            until_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Reason => {
                            if reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reason"));
                            }
                            reason__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SkippedModel => {
                            if skipped_model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("skippedModel"));
                            }
                            skipped_model__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(HostChanged {
                    harness: harness__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                    until_ms: until_ms__.unwrap_or_default(),
                    reason: reason__.unwrap_or_default(),
                    skipped_model: skipped_model__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.HostChanged", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Lease {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.env.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if !self.login.is_empty() {
            len += 1;
        }
        if self.key_helper {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Lease", len)?;
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if !self.login.is_empty() {
            struct_ser.serialize_field("login", &self.login)?;
        }
        if self.key_helper {
            struct_ser.serialize_field("keyHelper", &self.key_helper)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Lease {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "env",
            "expires_ms",
            "expiresMs",
            "login",
            "key_helper",
            "keyHelper",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Env,
            ExpiresMs,
            Login,
            KeyHelper,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "env" => Ok(GeneratedField::Env),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "login" => Ok(GeneratedField::Login),
                            "keyHelper" | "key_helper" => Ok(GeneratedField::KeyHelper),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Lease;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Lease")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Lease, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut env__ = None;
                let mut expires_ms__ = None;
                let mut login__ = None;
                let mut key_helper__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Login => {
                            if login__.is_some() {
                                return Err(serde::de::Error::duplicate_field("login"));
                            }
                            login__ = Some(map_.next_value()?);
                        }
                        GeneratedField::KeyHelper => {
                            if key_helper__.is_some() {
                                return Err(serde::de::Error::duplicate_field("keyHelper"));
                            }
                            key_helper__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Lease {
                    env: env__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    login: login__.unwrap_or_default(),
                    key_helper: key_helper__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Lease", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for LeaseGet {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.kinds.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.LeaseGet", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.kinds.is_empty() {
            struct_ser.serialize_field("kinds", &self.kinds)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for LeaseGet {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "kinds",
            "model",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Kinds,
            Model,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "kinds" => Ok(GeneratedField::Kinds),
                            "model" => Ok(GeneratedField::Model),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = LeaseGet;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.LeaseGet")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<LeaseGet, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut kinds__ = None;
                let mut model__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Kinds => {
                            if kinds__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kinds"));
                            }
                            kinds__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(LeaseGet {
                    run: run__.unwrap_or_default(),
                    kinds: kinds__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.LeaseGet", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for LeaseInfo {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.machine_name.is_empty() {
            len += 1;
        }
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.thread_title.is_empty() {
            len += 1;
        }
        if self.issued_ms != 0 {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.LeaseInfo", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.machine_name.is_empty() {
            struct_ser.serialize_field("machineName", &self.machine_name)?;
        }
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.thread_title.is_empty() {
            struct_ser.serialize_field("threadTitle", &self.thread_title)?;
        }
        if self.issued_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("issuedMs", ToString::to_string(&self.issued_ms).as_str())?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for LeaseInfo {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "machine_name",
            "machineName",
            "harness",
            "thread_title",
            "threadTitle",
            "issued_ms",
            "issuedMs",
            "expires_ms",
            "expiresMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            MachineName,
            Harness,
            ThreadTitle,
            IssuedMs,
            ExpiresMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "machineName" | "machine_name" => Ok(GeneratedField::MachineName),
                            "harness" => Ok(GeneratedField::Harness),
                            "threadTitle" | "thread_title" => Ok(GeneratedField::ThreadTitle),
                            "issuedMs" | "issued_ms" => Ok(GeneratedField::IssuedMs),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = LeaseInfo;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.LeaseInfo")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<LeaseInfo, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut machine_name__ = None;
                let mut harness__ = None;
                let mut thread_title__ = None;
                let mut issued_ms__ = None;
                let mut expires_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MachineName => {
                            if machine_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machineName"));
                            }
                            machine_name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ThreadTitle => {
                            if thread_title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadTitle"));
                            }
                            thread_title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::IssuedMs => {
                            if issued_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("issuedMs"));
                            }
                            issued_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(LeaseInfo {
                    run: run__.unwrap_or_default(),
                    machine_name: machine_name__.unwrap_or_default(),
                    harness: harness__.unwrap_or_default(),
                    thread_title: thread_title__.unwrap_or_default(),
                    issued_ms: issued_ms__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.LeaseInfo", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for LoginCode {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.code.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.LoginCode", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.code.is_empty() {
            struct_ser.serialize_field("code", &self.code)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for LoginCode {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "code",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Code,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "code" => Ok(GeneratedField::Code),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = LoginCode;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.LoginCode")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<LoginCode, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut code__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Code => {
                            if code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("code"));
                            }
                            code__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(LoginCode {
                    id: id__.unwrap_or_default(),
                    code: code__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.LoginCode", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for LoginReport {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.code.is_empty() {
            len += 1;
        }
        if !self.url.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if self.done {
            len += 1;
        }
        if self.ok {
            len += 1;
        }
        if !self.run.is_empty() {
            len += 1;
        }
        if self.paste {
            len += 1;
        }
        if !self.token.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.LoginReport", len)?;
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.code.is_empty() {
            struct_ser.serialize_field("code", &self.code)?;
        }
        if !self.url.is_empty() {
            struct_ser.serialize_field("url", &self.url)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if self.done {
            struct_ser.serialize_field("done", &self.done)?;
        }
        if self.ok {
            struct_ser.serialize_field("ok", &self.ok)?;
        }
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if self.paste {
            struct_ser.serialize_field("paste", &self.paste)?;
        }
        if !self.token.is_empty() {
            struct_ser.serialize_field("token", &self.token)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for LoginReport {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "harness",
            "code",
            "url",
            "expires_ms",
            "expiresMs",
            "done",
            "ok",
            "run",
            "paste",
            "token",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Harness,
            Code,
            Url,
            ExpiresMs,
            Done,
            Ok,
            Run,
            Paste,
            Token,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "harness" => Ok(GeneratedField::Harness),
                            "code" => Ok(GeneratedField::Code),
                            "url" => Ok(GeneratedField::Url),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "done" => Ok(GeneratedField::Done),
                            "ok" => Ok(GeneratedField::Ok),
                            "run" => Ok(GeneratedField::Run),
                            "paste" => Ok(GeneratedField::Paste),
                            "token" => Ok(GeneratedField::Token),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = LoginReport;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.LoginReport")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<LoginReport, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut harness__ = None;
                let mut code__ = None;
                let mut url__ = None;
                let mut expires_ms__ = None;
                let mut done__ = None;
                let mut ok__ = None;
                let mut run__ = None;
                let mut paste__ = None;
                let mut token__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Code => {
                            if code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("code"));
                            }
                            code__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Url => {
                            if url__.is_some() {
                                return Err(serde::de::Error::duplicate_field("url"));
                            }
                            url__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Done => {
                            if done__.is_some() {
                                return Err(serde::de::Error::duplicate_field("done"));
                            }
                            done__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Ok => {
                            if ok__.is_some() {
                                return Err(serde::de::Error::duplicate_field("ok"));
                            }
                            ok__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Paste => {
                            if paste__.is_some() {
                                return Err(serde::de::Error::duplicate_field("paste"));
                            }
                            paste__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Token => {
                            if token__.is_some() {
                                return Err(serde::de::Error::duplicate_field("token"));
                            }
                            token__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(LoginReport {
                    harness: harness__.unwrap_or_default(),
                    code: code__.unwrap_or_default(),
                    url: url__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    done: done__.unwrap_or_default(),
                    ok: ok__.unwrap_or_default(),
                    run: run__.unwrap_or_default(),
                    paste: paste__.unwrap_or_default(),
                    token: token__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.LoginReport", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for LoginRequired {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.machine.is_empty() {
            len += 1;
        }
        if !self.machine_name.is_empty() {
            len += 1;
        }
        if !self.code.is_empty() {
            len += 1;
        }
        if !self.url.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if self.paste {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.LoginRequired", len)?;
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.machine.is_empty() {
            struct_ser.serialize_field("machine", &self.machine)?;
        }
        if !self.machine_name.is_empty() {
            struct_ser.serialize_field("machineName", &self.machine_name)?;
        }
        if !self.code.is_empty() {
            struct_ser.serialize_field("code", &self.code)?;
        }
        if !self.url.is_empty() {
            struct_ser.serialize_field("url", &self.url)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if self.paste {
            struct_ser.serialize_field("paste", &self.paste)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for LoginRequired {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "harness",
            "machine",
            "machine_name",
            "machineName",
            "code",
            "url",
            "expires_ms",
            "expiresMs",
            "paste",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Harness,
            Machine,
            MachineName,
            Code,
            Url,
            ExpiresMs,
            Paste,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "harness" => Ok(GeneratedField::Harness),
                            "machine" => Ok(GeneratedField::Machine),
                            "machineName" | "machine_name" => Ok(GeneratedField::MachineName),
                            "code" => Ok(GeneratedField::Code),
                            "url" => Ok(GeneratedField::Url),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "paste" => Ok(GeneratedField::Paste),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = LoginRequired;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.LoginRequired")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<LoginRequired, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut harness__ = None;
                let mut machine__ = None;
                let mut machine_name__ = None;
                let mut code__ = None;
                let mut url__ = None;
                let mut expires_ms__ = None;
                let mut paste__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MachineName => {
                            if machine_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machineName"));
                            }
                            machine_name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Code => {
                            if code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("code"));
                            }
                            code__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Url => {
                            if url__.is_some() {
                                return Err(serde::de::Error::duplicate_field("url"));
                            }
                            url__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Paste => {
                            if paste__.is_some() {
                                return Err(serde::de::Error::duplicate_field("paste"));
                            }
                            paste__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(LoginRequired {
                    harness: harness__.unwrap_or_default(),
                    machine: machine__.unwrap_or_default(),
                    machine_name: machine_name__.unwrap_or_default(),
                    code: code__.unwrap_or_default(),
                    url: url__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    paste: paste__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.LoginRequired", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Machine {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.role.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.os.is_empty() {
            len += 1;
        }
        if !self.arch.is_empty() {
            len += 1;
        }
        if !self.apps.is_empty() {
            len += 1;
        }
        if !self.harnesses.is_empty() {
            len += 1;
        }
        if !self.status.is_empty() {
            len += 1;
        }
        if self.online {
            len += 1;
        }
        if !self.activity.is_empty() {
            len += 1;
        }
        if self.last_seen_ms != 0 {
            len += 1;
        }
        if !self.repos.is_empty() {
            len += 1;
        }
        if !self.version.is_empty() {
            len += 1;
        }
        if self.sandbox {
            len += 1;
        }
        if self.host_scripts {
            len += 1;
        }
        if !self.commands.is_empty() {
            len += 1;
        }
        if self.last_active_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Machine", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.role.is_empty() {
            struct_ser.serialize_field("role", &self.role)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.os.is_empty() {
            struct_ser.serialize_field("os", &self.os)?;
        }
        if !self.arch.is_empty() {
            struct_ser.serialize_field("arch", &self.arch)?;
        }
        if !self.apps.is_empty() {
            struct_ser.serialize_field("apps", &self.apps)?;
        }
        if !self.harnesses.is_empty() {
            struct_ser.serialize_field("harnesses", &self.harnesses)?;
        }
        if !self.status.is_empty() {
            struct_ser.serialize_field("status", &self.status)?;
        }
        if self.online {
            struct_ser.serialize_field("online", &self.online)?;
        }
        if !self.activity.is_empty() {
            struct_ser.serialize_field("activity", &self.activity)?;
        }
        if self.last_seen_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("lastSeenMs", ToString::to_string(&self.last_seen_ms).as_str())?;
        }
        if !self.repos.is_empty() {
            struct_ser.serialize_field("repos", &self.repos)?;
        }
        if !self.version.is_empty() {
            struct_ser.serialize_field("version", &self.version)?;
        }
        if self.sandbox {
            struct_ser.serialize_field("sandbox", &self.sandbox)?;
        }
        if self.host_scripts {
            struct_ser.serialize_field("hostScripts", &self.host_scripts)?;
        }
        if !self.commands.is_empty() {
            struct_ser.serialize_field("commands", &self.commands)?;
        }
        if self.last_active_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("lastActiveMs", ToString::to_string(&self.last_active_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Machine {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "name",
            "role",
            "env",
            "os",
            "arch",
            "apps",
            "harnesses",
            "status",
            "online",
            "activity",
            "last_seen_ms",
            "lastSeenMs",
            "repos",
            "version",
            "sandbox",
            "host_scripts",
            "hostScripts",
            "commands",
            "last_active_ms",
            "lastActiveMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Name,
            Role,
            Env,
            Os,
            Arch,
            Apps,
            Harnesses,
            Status,
            Online,
            Activity,
            LastSeenMs,
            Repos,
            Version,
            Sandbox,
            HostScripts,
            Commands,
            LastActiveMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "name" => Ok(GeneratedField::Name),
                            "role" => Ok(GeneratedField::Role),
                            "env" => Ok(GeneratedField::Env),
                            "os" => Ok(GeneratedField::Os),
                            "arch" => Ok(GeneratedField::Arch),
                            "apps" => Ok(GeneratedField::Apps),
                            "harnesses" => Ok(GeneratedField::Harnesses),
                            "status" => Ok(GeneratedField::Status),
                            "online" => Ok(GeneratedField::Online),
                            "activity" => Ok(GeneratedField::Activity),
                            "lastSeenMs" | "last_seen_ms" => Ok(GeneratedField::LastSeenMs),
                            "repos" => Ok(GeneratedField::Repos),
                            "version" => Ok(GeneratedField::Version),
                            "sandbox" => Ok(GeneratedField::Sandbox),
                            "hostScripts" | "host_scripts" => Ok(GeneratedField::HostScripts),
                            "commands" => Ok(GeneratedField::Commands),
                            "lastActiveMs" | "last_active_ms" => Ok(GeneratedField::LastActiveMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Machine;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Machine")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Machine, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut name__ = None;
                let mut role__ = None;
                let mut env__ = None;
                let mut os__ = None;
                let mut arch__ = None;
                let mut apps__ = None;
                let mut harnesses__ = None;
                let mut status__ = None;
                let mut online__ = None;
                let mut activity__ = None;
                let mut last_seen_ms__ = None;
                let mut repos__ = None;
                let mut version__ = None;
                let mut sandbox__ = None;
                let mut host_scripts__ = None;
                let mut commands__ = None;
                let mut last_active_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Role => {
                            if role__.is_some() {
                                return Err(serde::de::Error::duplicate_field("role"));
                            }
                            role__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Os => {
                            if os__.is_some() {
                                return Err(serde::de::Error::duplicate_field("os"));
                            }
                            os__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Arch => {
                            if arch__.is_some() {
                                return Err(serde::de::Error::duplicate_field("arch"));
                            }
                            arch__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Apps => {
                            if apps__.is_some() {
                                return Err(serde::de::Error::duplicate_field("apps"));
                            }
                            apps__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Harnesses => {
                            if harnesses__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harnesses"));
                            }
                            harnesses__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Status => {
                            if status__.is_some() {
                                return Err(serde::de::Error::duplicate_field("status"));
                            }
                            status__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Online => {
                            if online__.is_some() {
                                return Err(serde::de::Error::duplicate_field("online"));
                            }
                            online__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Activity => {
                            if activity__.is_some() {
                                return Err(serde::de::Error::duplicate_field("activity"));
                            }
                            activity__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LastSeenMs => {
                            if last_seen_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("lastSeenMs"));
                            }
                            last_seen_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Repos => {
                            if repos__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repos"));
                            }
                            repos__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Version => {
                            if version__.is_some() {
                                return Err(serde::de::Error::duplicate_field("version"));
                            }
                            version__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Sandbox => {
                            if sandbox__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sandbox"));
                            }
                            sandbox__ = Some(map_.next_value()?);
                        }
                        GeneratedField::HostScripts => {
                            if host_scripts__.is_some() {
                                return Err(serde::de::Error::duplicate_field("hostScripts"));
                            }
                            host_scripts__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Commands => {
                            if commands__.is_some() {
                                return Err(serde::de::Error::duplicate_field("commands"));
                            }
                            commands__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LastActiveMs => {
                            if last_active_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("lastActiveMs"));
                            }
                            last_active_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(Machine {
                    id: id__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    role: role__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    os: os__.unwrap_or_default(),
                    arch: arch__.unwrap_or_default(),
                    apps: apps__.unwrap_or_default(),
                    harnesses: harnesses__.unwrap_or_default(),
                    status: status__.unwrap_or_default(),
                    online: online__.unwrap_or_default(),
                    activity: activity__.unwrap_or_default(),
                    last_seen_ms: last_seen_ms__.unwrap_or_default(),
                    repos: repos__.unwrap_or_default(),
                    version: version__.unwrap_or_default(),
                    sandbox: sandbox__.unwrap_or_default(),
                    host_scripts: host_scripts__.unwrap_or_default(),
                    commands: commands__.unwrap_or_default(),
                    last_active_ms: last_active_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Machine", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for MachineDecide {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.machine.is_empty() {
            len += 1;
        }
        if !self.decision.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.harnesses.is_empty() {
            len += 1;
        }
        if self.host_scripts.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.MachineDecide", len)?;
        if !self.machine.is_empty() {
            struct_ser.serialize_field("machine", &self.machine)?;
        }
        if !self.decision.is_empty() {
            struct_ser.serialize_field("decision", &self.decision)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.harnesses.is_empty() {
            struct_ser.serialize_field("harnesses", &self.harnesses)?;
        }
        if let Some(v) = self.host_scripts.as_ref() {
            struct_ser.serialize_field("hostScripts", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for MachineDecide {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "machine",
            "decision",
            "env",
            "harnesses",
            "host_scripts",
            "hostScripts",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Machine,
            Decision,
            Env,
            Harnesses,
            HostScripts,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "machine" => Ok(GeneratedField::Machine),
                            "decision" => Ok(GeneratedField::Decision),
                            "env" => Ok(GeneratedField::Env),
                            "harnesses" => Ok(GeneratedField::Harnesses),
                            "hostScripts" | "host_scripts" => Ok(GeneratedField::HostScripts),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = MachineDecide;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.MachineDecide")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<MachineDecide, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut machine__ = None;
                let mut decision__ = None;
                let mut env__ = None;
                let mut harnesses__ = None;
                let mut host_scripts__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Decision => {
                            if decision__.is_some() {
                                return Err(serde::de::Error::duplicate_field("decision"));
                            }
                            decision__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Harnesses => {
                            if harnesses__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harnesses"));
                            }
                            harnesses__ = Some(map_.next_value()?);
                        }
                        GeneratedField::HostScripts => {
                            if host_scripts__.is_some() {
                                return Err(serde::de::Error::duplicate_field("hostScripts"));
                            }
                            host_scripts__ = map_.next_value()?;
                        }
                    }
                }
                Ok(MachineDecide {
                    machine: machine__.unwrap_or_default(),
                    decision: decision__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    harnesses: harnesses__.unwrap_or_default(),
                    host_scripts: host_scripts__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.MachineDecide", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for MachineList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.MachineList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for MachineList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = MachineList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.MachineList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<MachineList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(MachineList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.MachineList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Machines {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.machines.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Machines", len)?;
        if !self.machines.is_empty() {
            struct_ser.serialize_field("machines", &self.machines)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Machines {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "machines",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Machines,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "machines" => Ok(GeneratedField::Machines),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Machines;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Machines")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Machines, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut machines__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Machines => {
                            if machines__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            machines__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Machines {
                    machines: machines__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Machines", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ModelChanged {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.model.is_empty() {
            len += 1;
        }
        if !self.by.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ModelChanged", len)?;
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        if !self.by.is_empty() {
            struct_ser.serialize_field("by", &self.by)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ModelChanged {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "model",
            "by",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Model,
            By,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "model" => Ok(GeneratedField::Model),
                            "by" => Ok(GeneratedField::By),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ModelChanged;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ModelChanged")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ModelChanged, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut model__ = None;
                let mut by__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                        GeneratedField::By => {
                            if by__.is_some() {
                                return Err(serde::de::Error::duplicate_field("by"));
                            }
                            by__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ModelChanged {
                    model: model__.unwrap_or_default(),
                    by: by__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ModelChanged", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Needs {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.os.is_empty() {
            len += 1;
        }
        if !self.apps.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.repo.is_empty() {
            len += 1;
        }
        if !self.secrets.is_empty() {
            len += 1;
        }
        if !self.prefer.is_empty() {
            len += 1;
        }
        if !self.runtime.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Needs", len)?;
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.os.is_empty() {
            struct_ser.serialize_field("os", &self.os)?;
        }
        if !self.apps.is_empty() {
            struct_ser.serialize_field("apps", &self.apps)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.repo.is_empty() {
            struct_ser.serialize_field("repo", &self.repo)?;
        }
        if !self.secrets.is_empty() {
            struct_ser.serialize_field("secrets", &self.secrets)?;
        }
        if !self.prefer.is_empty() {
            struct_ser.serialize_field("prefer", &self.prefer)?;
        }
        if !self.runtime.is_empty() {
            struct_ser.serialize_field("runtime", &self.runtime)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Needs {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "kind",
            "os",
            "apps",
            "env",
            "repo",
            "secrets",
            "prefer",
            "runtime",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Kind,
            Os,
            Apps,
            Env,
            Repo,
            Secrets,
            Prefer,
            Runtime,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "kind" => Ok(GeneratedField::Kind),
                            "os" => Ok(GeneratedField::Os),
                            "apps" => Ok(GeneratedField::Apps),
                            "env" => Ok(GeneratedField::Env),
                            "repo" => Ok(GeneratedField::Repo),
                            "secrets" => Ok(GeneratedField::Secrets),
                            "prefer" => Ok(GeneratedField::Prefer),
                            "runtime" => Ok(GeneratedField::Runtime),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Needs;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Needs")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Needs, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut kind__ = None;
                let mut os__ = None;
                let mut apps__ = None;
                let mut env__ = None;
                let mut repo__ = None;
                let mut secrets__ = None;
                let mut prefer__ = None;
                let mut runtime__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Os => {
                            if os__.is_some() {
                                return Err(serde::de::Error::duplicate_field("os"));
                            }
                            os__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Apps => {
                            if apps__.is_some() {
                                return Err(serde::de::Error::duplicate_field("apps"));
                            }
                            apps__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Repo => {
                            if repo__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repo"));
                            }
                            repo__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Secrets => {
                            if secrets__.is_some() {
                                return Err(serde::de::Error::duplicate_field("secrets"));
                            }
                            secrets__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Prefer => {
                            if prefer__.is_some() {
                                return Err(serde::de::Error::duplicate_field("prefer"));
                            }
                            prefer__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Runtime => {
                            if runtime__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runtime"));
                            }
                            runtime__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Needs {
                    kind: kind__.unwrap_or_default(),
                    os: os__.unwrap_or_default(),
                    apps: apps__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    repo: repo__.unwrap_or_default(),
                    secrets: secrets__.unwrap_or_default(),
                    prefer: prefer__.unwrap_or_default(),
                    runtime: runtime__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Needs", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NodeCallList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.calls.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.NodeCallList", len)?;
        if !self.calls.is_empty() {
            struct_ser.serialize_field("calls", &self.calls)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NodeCallList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "calls",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Calls,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "calls" => Ok(GeneratedField::Calls),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NodeCallList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.NodeCallList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NodeCallList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut calls__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Calls => {
                            if calls__.is_some() {
                                return Err(serde::de::Error::duplicate_field("calls"));
                            }
                            calls__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(NodeCallList {
                    calls: calls__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.NodeCallList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NodeCalls {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.machine.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.NodeCalls", len)?;
        if !self.machine.is_empty() {
            struct_ser.serialize_field("machine", &self.machine)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NodeCalls {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "machine",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Machine,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "machine" => Ok(GeneratedField::Machine),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NodeCalls;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.NodeCalls")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NodeCalls, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut machine__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(NodeCalls {
                    machine: machine__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.NodeCalls", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Ok {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.Ok", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Ok {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Ok;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Ok")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Ok, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(Ok {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Ok", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Other {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.raw_json.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Other", len)?;
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.raw_json.is_empty() {
            struct_ser.serialize_field("rawJson", &self.raw_json)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Other {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "harness",
            "raw_json",
            "rawJson",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Harness,
            RawJson,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "harness" => Ok(GeneratedField::Harness),
                            "rawJson" | "raw_json" => Ok(GeneratedField::RawJson),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Other;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Other")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Other, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut harness__ = None;
                let mut raw_json__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::RawJson => {
                            if raw_json__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rawJson"));
                            }
                            raw_json__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Other {
                    harness: harness__.unwrap_or_default(),
                    raw_json: raw_json__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Other", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Output {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.url.is_empty() {
            len += 1;
        }
        if !self.blob.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Output", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.url.is_empty() {
            struct_ser.serialize_field("url", &self.url)?;
        }
        if !self.blob.is_empty() {
            struct_ser.serialize_field("blob", &self.blob)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Output {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "kind",
            "name",
            "url",
            "blob",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Kind,
            Name,
            Url,
            Blob,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "kind" => Ok(GeneratedField::Kind),
                            "name" => Ok(GeneratedField::Name),
                            "url" => Ok(GeneratedField::Url),
                            "blob" => Ok(GeneratedField::Blob),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Output;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Output")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Output, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut kind__ = None;
                let mut name__ = None;
                let mut url__ = None;
                let mut blob__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Url => {
                            if url__.is_some() {
                                return Err(serde::de::Error::duplicate_field("url"));
                            }
                            url__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Blob => {
                            if blob__.is_some() {
                                return Err(serde::de::Error::duplicate_field("blob"));
                            }
                            blob__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Output {
                    id: id__.unwrap_or_default(),
                    kind: kind__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    url: url__.unwrap_or_default(),
                    blob: blob__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Output", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for OutputAdded {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.output.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.OutputAdded", len)?;
        if let Some(v) = self.output.as_ref() {
            struct_ser.serialize_field("output", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for OutputAdded {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "output",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Output,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "output" => Ok(GeneratedField::Output),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = OutputAdded;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.OutputAdded")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<OutputAdded, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut output__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Output => {
                            if output__.is_some() {
                                return Err(serde::de::Error::duplicate_field("output"));
                            }
                            output__ = map_.next_value()?;
                        }
                    }
                }
                Ok(OutputAdded {
                    output: output__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.OutputAdded", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for OutputItem {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.output.is_some() {
            len += 1;
        }
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.thread_title.is_empty() {
            len += 1;
        }
        if self.created_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.OutputItem", len)?;
        if let Some(v) = self.output.as_ref() {
            struct_ser.serialize_field("output", v)?;
        }
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.thread_title.is_empty() {
            struct_ser.serialize_field("threadTitle", &self.thread_title)?;
        }
        if self.created_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("createdMs", ToString::to_string(&self.created_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for OutputItem {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "output",
            "thread",
            "thread_title",
            "threadTitle",
            "created_ms",
            "createdMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Output,
            Thread,
            ThreadTitle,
            CreatedMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "output" => Ok(GeneratedField::Output),
                            "thread" => Ok(GeneratedField::Thread),
                            "threadTitle" | "thread_title" => Ok(GeneratedField::ThreadTitle),
                            "createdMs" | "created_ms" => Ok(GeneratedField::CreatedMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = OutputItem;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.OutputItem")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<OutputItem, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut output__ = None;
                let mut thread__ = None;
                let mut thread_title__ = None;
                let mut created_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Output => {
                            if output__.is_some() {
                                return Err(serde::de::Error::duplicate_field("output"));
                            }
                            output__ = map_.next_value()?;
                        }
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ThreadTitle => {
                            if thread_title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadTitle"));
                            }
                            thread_title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CreatedMs => {
                            if created_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("createdMs"));
                            }
                            created_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(OutputItem {
                    output: output__,
                    thread: thread__.unwrap_or_default(),
                    thread_title: thread_title__.unwrap_or_default(),
                    created_ms: created_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.OutputItem", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for OutputList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.project.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.OutputList", len)?;
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for OutputList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "project",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Project,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "project" => Ok(GeneratedField::Project),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = OutputList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.OutputList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<OutputList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut project__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(OutputList {
                    project: project__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.OutputList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Outputs {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.outputs.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Outputs", len)?;
        if !self.outputs.is_empty() {
            struct_ser.serialize_field("outputs", &self.outputs)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Outputs {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "outputs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Outputs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "outputs" => Ok(GeneratedField::Outputs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Outputs;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Outputs")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Outputs, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut outputs__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Outputs => {
                            if outputs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputs"));
                            }
                            outputs__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Outputs {
                    outputs: outputs__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Outputs", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PairJoin {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.code.is_empty() {
            len += 1;
        }
        if !self.public_key.is_empty() {
            len += 1;
        }
        if self.facts.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.PairJoin", len)?;
        if !self.code.is_empty() {
            struct_ser.serialize_field("code", &self.code)?;
        }
        if !self.public_key.is_empty() {
            struct_ser.serialize_field("publicKey", &self.public_key)?;
        }
        if let Some(v) = self.facts.as_ref() {
            struct_ser.serialize_field("facts", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PairJoin {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "code",
            "public_key",
            "publicKey",
            "facts",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Code,
            PublicKey,
            Facts,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "code" => Ok(GeneratedField::Code),
                            "publicKey" | "public_key" => Ok(GeneratedField::PublicKey),
                            "facts" => Ok(GeneratedField::Facts),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PairJoin;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.PairJoin")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PairJoin, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut code__ = None;
                let mut public_key__ = None;
                let mut facts__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Code => {
                            if code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("code"));
                            }
                            code__ = Some(map_.next_value()?);
                        }
                        GeneratedField::PublicKey => {
                            if public_key__.is_some() {
                                return Err(serde::de::Error::duplicate_field("publicKey"));
                            }
                            public_key__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Facts => {
                            if facts__.is_some() {
                                return Err(serde::de::Error::duplicate_field("facts"));
                            }
                            facts__ = map_.next_value()?;
                        }
                    }
                }
                Ok(PairJoin {
                    code: code__.unwrap_or_default(),
                    public_key: public_key__.unwrap_or_default(),
                    facts: facts__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.PairJoin", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PairProve {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.signature.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.PairProve", len)?;
        if !self.signature.is_empty() {
            struct_ser.serialize_field("signature", &self.signature)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PairProve {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "signature",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Signature,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "signature" => Ok(GeneratedField::Signature),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PairProve;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.PairProve")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PairProve, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut signature__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Signature => {
                            if signature__.is_some() {
                                return Err(serde::de::Error::duplicate_field("signature"));
                            }
                            signature__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PairProve {
                    signature: signature__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.PairProve", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PairResult {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.machine_id.is_empty() {
            len += 1;
        }
        if !self.cert_pem.is_empty() {
            len += 1;
        }
        if !self.ca_pem.is_empty() {
            len += 1;
        }
        if !self.daemon_url.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.PairResult", len)?;
        if !self.machine_id.is_empty() {
            struct_ser.serialize_field("machineId", &self.machine_id)?;
        }
        if !self.cert_pem.is_empty() {
            struct_ser.serialize_field("certPem", &self.cert_pem)?;
        }
        if !self.ca_pem.is_empty() {
            struct_ser.serialize_field("caPem", &self.ca_pem)?;
        }
        if !self.daemon_url.is_empty() {
            struct_ser.serialize_field("daemonUrl", &self.daemon_url)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PairResult {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "machine_id",
            "machineId",
            "cert_pem",
            "certPem",
            "ca_pem",
            "caPem",
            "daemon_url",
            "daemonUrl",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            MachineId,
            CertPem,
            CaPem,
            DaemonUrl,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "machineId" | "machine_id" => Ok(GeneratedField::MachineId),
                            "certPem" | "cert_pem" => Ok(GeneratedField::CertPem),
                            "caPem" | "ca_pem" => Ok(GeneratedField::CaPem),
                            "daemonUrl" | "daemon_url" => Ok(GeneratedField::DaemonUrl),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PairResult;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.PairResult")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PairResult, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut machine_id__ = None;
                let mut cert_pem__ = None;
                let mut ca_pem__ = None;
                let mut daemon_url__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::MachineId => {
                            if machine_id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machineId"));
                            }
                            machine_id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CertPem => {
                            if cert_pem__.is_some() {
                                return Err(serde::de::Error::duplicate_field("certPem"));
                            }
                            cert_pem__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CaPem => {
                            if ca_pem__.is_some() {
                                return Err(serde::de::Error::duplicate_field("caPem"));
                            }
                            ca_pem__ = Some(map_.next_value()?);
                        }
                        GeneratedField::DaemonUrl => {
                            if daemon_url__.is_some() {
                                return Err(serde::de::Error::duplicate_field("daemonUrl"));
                            }
                            daemon_url__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PairResult {
                    machine_id: machine_id__.unwrap_or_default(),
                    cert_pem: cert_pem__.unwrap_or_default(),
                    ca_pem: ca_pem__.unwrap_or_default(),
                    daemon_url: daemon_url__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.PairResult", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PeerMessage {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.from_thread.is_empty() {
            len += 1;
        }
        if !self.from_title.is_empty() {
            len += 1;
        }
        if !self.trust.is_empty() {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.mode.is_empty() {
            len += 1;
        }
        if !self.reply_to.is_empty() {
            len += 1;
        }
        if !self.to_thread.is_empty() {
            len += 1;
        }
        if !self.to_title.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.PeerMessage", len)?;
        if !self.from_thread.is_empty() {
            struct_ser.serialize_field("fromThread", &self.from_thread)?;
        }
        if !self.from_title.is_empty() {
            struct_ser.serialize_field("fromTitle", &self.from_title)?;
        }
        if !self.trust.is_empty() {
            struct_ser.serialize_field("trust", &self.trust)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.mode.is_empty() {
            struct_ser.serialize_field("mode", &self.mode)?;
        }
        if !self.reply_to.is_empty() {
            struct_ser.serialize_field("replyTo", &self.reply_to)?;
        }
        if !self.to_thread.is_empty() {
            struct_ser.serialize_field("toThread", &self.to_thread)?;
        }
        if !self.to_title.is_empty() {
            struct_ser.serialize_field("toTitle", &self.to_title)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PeerMessage {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "from_thread",
            "fromThread",
            "from_title",
            "fromTitle",
            "trust",
            "text",
            "id",
            "mode",
            "reply_to",
            "replyTo",
            "to_thread",
            "toThread",
            "to_title",
            "toTitle",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            FromThread,
            FromTitle,
            Trust,
            Text,
            Id,
            Mode,
            ReplyTo,
            ToThread,
            ToTitle,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "fromThread" | "from_thread" => Ok(GeneratedField::FromThread),
                            "fromTitle" | "from_title" => Ok(GeneratedField::FromTitle),
                            "trust" => Ok(GeneratedField::Trust),
                            "text" => Ok(GeneratedField::Text),
                            "id" => Ok(GeneratedField::Id),
                            "mode" => Ok(GeneratedField::Mode),
                            "replyTo" | "reply_to" => Ok(GeneratedField::ReplyTo),
                            "toThread" | "to_thread" => Ok(GeneratedField::ToThread),
                            "toTitle" | "to_title" => Ok(GeneratedField::ToTitle),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PeerMessage;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.PeerMessage")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PeerMessage, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut from_thread__ = None;
                let mut from_title__ = None;
                let mut trust__ = None;
                let mut text__ = None;
                let mut id__ = None;
                let mut mode__ = None;
                let mut reply_to__ = None;
                let mut to_thread__ = None;
                let mut to_title__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::FromThread => {
                            if from_thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("fromThread"));
                            }
                            from_thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::FromTitle => {
                            if from_title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("fromTitle"));
                            }
                            from_title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Trust => {
                            if trust__.is_some() {
                                return Err(serde::de::Error::duplicate_field("trust"));
                            }
                            trust__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Mode => {
                            if mode__.is_some() {
                                return Err(serde::de::Error::duplicate_field("mode"));
                            }
                            mode__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ReplyTo => {
                            if reply_to__.is_some() {
                                return Err(serde::de::Error::duplicate_field("replyTo"));
                            }
                            reply_to__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ToThread => {
                            if to_thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("toThread"));
                            }
                            to_thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ToTitle => {
                            if to_title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("toTitle"));
                            }
                            to_title__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PeerMessage {
                    from_thread: from_thread__.unwrap_or_default(),
                    from_title: from_title__.unwrap_or_default(),
                    trust: trust__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                    id: id__.unwrap_or_default(),
                    mode: mode__.unwrap_or_default(),
                    reply_to: reply_to__.unwrap_or_default(),
                    to_thread: to_thread__.unwrap_or_default(),
                    to_title: to_title__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.PeerMessage", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PlanUpdate {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.steps.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.PlanUpdate", len)?;
        if !self.steps.is_empty() {
            struct_ser.serialize_field("steps", &self.steps)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PlanUpdate {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "steps",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Steps,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "steps" => Ok(GeneratedField::Steps),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PlanUpdate;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.PlanUpdate")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PlanUpdate, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut steps__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Steps => {
                            if steps__.is_some() {
                                return Err(serde::de::Error::duplicate_field("steps"));
                            }
                            steps__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PlanUpdate {
                    steps: steps__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.PlanUpdate", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Project {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.instructions.is_empty() {
            len += 1;
        }
        if self.created_ms != 0 {
            len += 1;
        }
        if self.needs_you != 0 {
            len += 1;
        }
        if !self.repos.is_empty() {
            len += 1;
        }
        if !self.machines.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if self.open_threads != 0 {
            len += 1;
        }
        if !self.session_visibility.is_empty() {
            len += 1;
        }
        if !self.icon.is_empty() {
            len += 1;
        }
        if !self.color.is_empty() {
            len += 1;
        }
        if self.active_threads != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Project", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.instructions.is_empty() {
            struct_ser.serialize_field("instructions", &self.instructions)?;
        }
        if self.created_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("createdMs", ToString::to_string(&self.created_ms).as_str())?;
        }
        if self.needs_you != 0 {
            struct_ser.serialize_field("needsYou", &self.needs_you)?;
        }
        if !self.repos.is_empty() {
            struct_ser.serialize_field("repos", &self.repos)?;
        }
        if !self.machines.is_empty() {
            struct_ser.serialize_field("machines", &self.machines)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if self.open_threads != 0 {
            struct_ser.serialize_field("openThreads", &self.open_threads)?;
        }
        if !self.session_visibility.is_empty() {
            struct_ser.serialize_field("sessionVisibility", &self.session_visibility)?;
        }
        if !self.icon.is_empty() {
            struct_ser.serialize_field("icon", &self.icon)?;
        }
        if !self.color.is_empty() {
            struct_ser.serialize_field("color", &self.color)?;
        }
        if self.active_threads != 0 {
            struct_ser.serialize_field("activeThreads", &self.active_threads)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Project {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "name",
            "instructions",
            "created_ms",
            "createdMs",
            "needs_you",
            "needsYou",
            "repos",
            "machines",
            "env",
            "open_threads",
            "openThreads",
            "session_visibility",
            "sessionVisibility",
            "icon",
            "color",
            "active_threads",
            "activeThreads",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Name,
            Instructions,
            CreatedMs,
            NeedsYou,
            Repos,
            Machines,
            Env,
            OpenThreads,
            SessionVisibility,
            Icon,
            Color,
            ActiveThreads,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "name" => Ok(GeneratedField::Name),
                            "instructions" => Ok(GeneratedField::Instructions),
                            "createdMs" | "created_ms" => Ok(GeneratedField::CreatedMs),
                            "needsYou" | "needs_you" => Ok(GeneratedField::NeedsYou),
                            "repos" => Ok(GeneratedField::Repos),
                            "machines" => Ok(GeneratedField::Machines),
                            "env" => Ok(GeneratedField::Env),
                            "openThreads" | "open_threads" => Ok(GeneratedField::OpenThreads),
                            "sessionVisibility" | "session_visibility" => Ok(GeneratedField::SessionVisibility),
                            "icon" => Ok(GeneratedField::Icon),
                            "color" => Ok(GeneratedField::Color),
                            "activeThreads" | "active_threads" => Ok(GeneratedField::ActiveThreads),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Project;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Project")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Project, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut name__ = None;
                let mut instructions__ = None;
                let mut created_ms__ = None;
                let mut needs_you__ = None;
                let mut repos__ = None;
                let mut machines__ = None;
                let mut env__ = None;
                let mut open_threads__ = None;
                let mut session_visibility__ = None;
                let mut icon__ = None;
                let mut color__ = None;
                let mut active_threads__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Instructions => {
                            if instructions__.is_some() {
                                return Err(serde::de::Error::duplicate_field("instructions"));
                            }
                            instructions__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CreatedMs => {
                            if created_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("createdMs"));
                            }
                            created_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::NeedsYou => {
                            if needs_you__.is_some() {
                                return Err(serde::de::Error::duplicate_field("needsYou"));
                            }
                            needs_you__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Repos => {
                            if repos__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repos"));
                            }
                            repos__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machines => {
                            if machines__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            machines__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::OpenThreads => {
                            if open_threads__.is_some() {
                                return Err(serde::de::Error::duplicate_field("openThreads"));
                            }
                            open_threads__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::SessionVisibility => {
                            if session_visibility__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sessionVisibility"));
                            }
                            session_visibility__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Icon => {
                            if icon__.is_some() {
                                return Err(serde::de::Error::duplicate_field("icon"));
                            }
                            icon__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Color => {
                            if color__.is_some() {
                                return Err(serde::de::Error::duplicate_field("color"));
                            }
                            color__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ActiveThreads => {
                            if active_threads__.is_some() {
                                return Err(serde::de::Error::duplicate_field("activeThreads"));
                            }
                            active_threads__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(Project {
                    id: id__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    instructions: instructions__.unwrap_or_default(),
                    created_ms: created_ms__.unwrap_or_default(),
                    needs_you: needs_you__.unwrap_or_default(),
                    repos: repos__.unwrap_or_default(),
                    machines: machines__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    open_threads: open_threads__.unwrap_or_default(),
                    session_visibility: session_visibility__.unwrap_or_default(),
                    icon: icon__.unwrap_or_default(),
                    color: color__.unwrap_or_default(),
                    active_threads: active_threads__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Project", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ProjectCreate {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.instructions.is_empty() {
            len += 1;
        }
        if !self.repos.is_empty() {
            len += 1;
        }
        if !self.machines.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.session_visibility.is_empty() {
            len += 1;
        }
        if !self.icon.is_empty() {
            len += 1;
        }
        if !self.color.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ProjectCreate", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.instructions.is_empty() {
            struct_ser.serialize_field("instructions", &self.instructions)?;
        }
        if !self.repos.is_empty() {
            struct_ser.serialize_field("repos", &self.repos)?;
        }
        if !self.machines.is_empty() {
            struct_ser.serialize_field("machines", &self.machines)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.session_visibility.is_empty() {
            struct_ser.serialize_field("sessionVisibility", &self.session_visibility)?;
        }
        if !self.icon.is_empty() {
            struct_ser.serialize_field("icon", &self.icon)?;
        }
        if !self.color.is_empty() {
            struct_ser.serialize_field("color", &self.color)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ProjectCreate {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "instructions",
            "repos",
            "machines",
            "env",
            "session_visibility",
            "sessionVisibility",
            "icon",
            "color",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Instructions,
            Repos,
            Machines,
            Env,
            SessionVisibility,
            Icon,
            Color,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "name" => Ok(GeneratedField::Name),
                            "instructions" => Ok(GeneratedField::Instructions),
                            "repos" => Ok(GeneratedField::Repos),
                            "machines" => Ok(GeneratedField::Machines),
                            "env" => Ok(GeneratedField::Env),
                            "sessionVisibility" | "session_visibility" => Ok(GeneratedField::SessionVisibility),
                            "icon" => Ok(GeneratedField::Icon),
                            "color" => Ok(GeneratedField::Color),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ProjectCreate;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ProjectCreate")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ProjectCreate, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut instructions__ = None;
                let mut repos__ = None;
                let mut machines__ = None;
                let mut env__ = None;
                let mut session_visibility__ = None;
                let mut icon__ = None;
                let mut color__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Instructions => {
                            if instructions__.is_some() {
                                return Err(serde::de::Error::duplicate_field("instructions"));
                            }
                            instructions__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Repos => {
                            if repos__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repos"));
                            }
                            repos__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machines => {
                            if machines__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            machines__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SessionVisibility => {
                            if session_visibility__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sessionVisibility"));
                            }
                            session_visibility__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Icon => {
                            if icon__.is_some() {
                                return Err(serde::de::Error::duplicate_field("icon"));
                            }
                            icon__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Color => {
                            if color__.is_some() {
                                return Err(serde::de::Error::duplicate_field("color"));
                            }
                            color__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ProjectCreate {
                    name: name__.unwrap_or_default(),
                    instructions: instructions__.unwrap_or_default(),
                    repos: repos__.unwrap_or_default(),
                    machines: machines__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    session_visibility: session_visibility__.unwrap_or_default(),
                    icon: icon__.unwrap_or_default(),
                    color: color__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ProjectCreate", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ProjectList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.ProjectList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ProjectList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ProjectList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ProjectList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ProjectList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(ProjectList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ProjectList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ProjectResult {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.project.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ProjectResult", len)?;
        if let Some(v) = self.project.as_ref() {
            struct_ser.serialize_field("project", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ProjectResult {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "project",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Project,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "project" => Ok(GeneratedField::Project),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ProjectResult;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ProjectResult")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ProjectResult, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut project__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ProjectResult {
                    project: project__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ProjectResult", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ProjectUpdate {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.instructions.is_empty() {
            len += 1;
        }
        if !self.repos.is_empty() {
            len += 1;
        }
        if !self.machines.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.session_visibility.is_empty() {
            len += 1;
        }
        if !self.icon.is_empty() {
            len += 1;
        }
        if !self.color.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ProjectUpdate", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.instructions.is_empty() {
            struct_ser.serialize_field("instructions", &self.instructions)?;
        }
        if !self.repos.is_empty() {
            struct_ser.serialize_field("repos", &self.repos)?;
        }
        if !self.machines.is_empty() {
            struct_ser.serialize_field("machines", &self.machines)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.session_visibility.is_empty() {
            struct_ser.serialize_field("sessionVisibility", &self.session_visibility)?;
        }
        if !self.icon.is_empty() {
            struct_ser.serialize_field("icon", &self.icon)?;
        }
        if !self.color.is_empty() {
            struct_ser.serialize_field("color", &self.color)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ProjectUpdate {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "name",
            "instructions",
            "repos",
            "machines",
            "env",
            "session_visibility",
            "sessionVisibility",
            "icon",
            "color",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Name,
            Instructions,
            Repos,
            Machines,
            Env,
            SessionVisibility,
            Icon,
            Color,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "name" => Ok(GeneratedField::Name),
                            "instructions" => Ok(GeneratedField::Instructions),
                            "repos" => Ok(GeneratedField::Repos),
                            "machines" => Ok(GeneratedField::Machines),
                            "env" => Ok(GeneratedField::Env),
                            "sessionVisibility" | "session_visibility" => Ok(GeneratedField::SessionVisibility),
                            "icon" => Ok(GeneratedField::Icon),
                            "color" => Ok(GeneratedField::Color),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ProjectUpdate;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ProjectUpdate")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ProjectUpdate, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut name__ = None;
                let mut instructions__ = None;
                let mut repos__ = None;
                let mut machines__ = None;
                let mut env__ = None;
                let mut session_visibility__ = None;
                let mut icon__ = None;
                let mut color__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Instructions => {
                            if instructions__.is_some() {
                                return Err(serde::de::Error::duplicate_field("instructions"));
                            }
                            instructions__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Repos => {
                            if repos__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repos"));
                            }
                            repos__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machines => {
                            if machines__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            machines__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SessionVisibility => {
                            if session_visibility__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sessionVisibility"));
                            }
                            session_visibility__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Icon => {
                            if icon__.is_some() {
                                return Err(serde::de::Error::duplicate_field("icon"));
                            }
                            icon__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Color => {
                            if color__.is_some() {
                                return Err(serde::de::Error::duplicate_field("color"));
                            }
                            color__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ProjectUpdate {
                    id: id__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    instructions: instructions__.unwrap_or_default(),
                    repos: repos__.unwrap_or_default(),
                    machines: machines__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    session_visibility: session_visibility__.unwrap_or_default(),
                    icon: icon__.unwrap_or_default(),
                    color: color__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ProjectUpdate", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Projects {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.projects.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Projects", len)?;
        if !self.projects.is_empty() {
            struct_ser.serialize_field("projects", &self.projects)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Projects {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "projects",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Projects,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "projects" => Ok(GeneratedField::Projects),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Projects;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Projects")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Projects, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut projects__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Projects => {
                            if projects__.is_some() {
                                return Err(serde::de::Error::duplicate_field("projects"));
                            }
                            projects__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Projects {
                    projects: projects__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Projects", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Question {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.thread.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Question", len)?;
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Question {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "text",
            "thread",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Text,
            Thread,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "text" => Ok(GeneratedField::Text),
                            "thread" => Ok(GeneratedField::Thread),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Question;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Question")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Question, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut text__ = None;
                let mut thread__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Question {
                    text: text__.unwrap_or_default(),
                    thread: thread__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Question", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for QuietLine {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.text.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.QuietLine", len)?;
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for QuietLine {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "text",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Text,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "text" => Ok(GeneratedField::Text),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = QuietLine;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.QuietLine")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<QuietLine, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut text__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(QuietLine {
                    text: text__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.QuietLine", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RepoList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.RepoList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RepoList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RepoList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RepoList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RepoList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(RepoList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RepoList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Repos {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.repos.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Repos", len)?;
        if !self.repos.is_empty() {
            struct_ser.serialize_field("repos", &self.repos)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Repos {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "repos",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Repos,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "repos" => Ok(GeneratedField::Repos),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Repos;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Repos")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Repos, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut repos__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Repos => {
                            if repos__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repos"));
                            }
                            repos__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Repos {
                    repos: repos__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Repos", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Request {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.method.is_empty() {
            len += 1;
        }
        if !self.idem.is_empty() {
            len += 1;
        }
        if self.params.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Request", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.method.is_empty() {
            struct_ser.serialize_field("method", &self.method)?;
        }
        if !self.idem.is_empty() {
            struct_ser.serialize_field("idem", &self.idem)?;
        }
        if let Some(v) = self.params.as_ref() {
            match v {
                request::Params::Subscribe(v) => {
                    struct_ser.serialize_field("subscribe", v)?;
                }
                request::Params::Unsubscribe(v) => {
                    struct_ser.serialize_field("unsubscribe", v)?;
                }
                request::Params::ProjectCreate(v) => {
                    struct_ser.serialize_field("projectCreate", v)?;
                }
                request::Params::ProjectList(v) => {
                    struct_ser.serialize_field("projectList", v)?;
                }
                request::Params::ChatSend(v) => {
                    struct_ser.serialize_field("chatSend", v)?;
                }
                request::Params::ThreadSend(v) => {
                    struct_ser.serialize_field("threadSend", v)?;
                }
                request::Params::ThreadSetModel(v) => {
                    struct_ser.serialize_field("threadSetModel", v)?;
                }
                request::Params::ThreadList(v) => {
                    struct_ser.serialize_field("threadList", v)?;
                }
                request::Params::ThreadGet(v) => {
                    struct_ser.serialize_field("threadGet", v)?;
                }
                request::Params::DecisionAnswer(v) => {
                    struct_ser.serialize_field("decisionAnswer", v)?;
                }
                request::Params::SetupCodeCreate(v) => {
                    struct_ser.serialize_field("setupCodeCreate", v)?;
                }
                request::Params::MachineList(v) => {
                    struct_ser.serialize_field("machineList", v)?;
                }
                request::Params::MachineDecide(v) => {
                    struct_ser.serialize_field("machineDecide", v)?;
                }
                request::Params::ApprovalList(v) => {
                    struct_ser.serialize_field("approvalList", v)?;
                }
                request::Params::ApprovalResolve(v) => {
                    struct_ser.serialize_field("approvalResolve", v)?;
                }
                request::Params::CredentialSet(v) => {
                    struct_ser.serialize_field("credentialSet", v)?;
                }
                request::Params::CredentialList(v) => {
                    struct_ser.serialize_field("credentialList", v)?;
                }
                request::Params::UsageList(v) => {
                    struct_ser.serialize_field("usageList", v)?;
                }
                request::Params::ScreenWatch(v) => {
                    struct_ser.serialize_field("screenWatch", v)?;
                }
                request::Params::ScreenControl(v) => {
                    struct_ser.serialize_field("screenControl", v)?;
                }
                request::Params::ScreenInput(v) => {
                    struct_ser.serialize_field("screenInput", v)?;
                }
                request::Params::SettingsGet(v) => {
                    struct_ser.serialize_field("settingsGet", v)?;
                }
                request::Params::SettingsSet(v) => {
                    struct_ser.serialize_field("settingsSet", v)?;
                }
                request::Params::RepoList(v) => {
                    struct_ser.serialize_field("repoList", v)?;
                }
                request::Params::RuleList(v) => {
                    struct_ser.serialize_field("ruleList", v)?;
                }
                request::Params::RuleDelete(v) => {
                    struct_ser.serialize_field("ruleDelete", v)?;
                }
                request::Params::CredentialRevoke(v) => {
                    struct_ser.serialize_field("credentialRevoke", v)?;
                }
                request::Params::AgentList(v) => {
                    struct_ser.serialize_field("agentList", v)?;
                }
                request::Params::AgentSet(v) => {
                    struct_ser.serialize_field("agentSet", v)?;
                }
                request::Params::AgentDelete(v) => {
                    struct_ser.serialize_field("agentDelete", v)?;
                }
                request::Params::OutputList(v) => {
                    struct_ser.serialize_field("outputList", v)?;
                }
                request::Params::ScheduleList(v) => {
                    struct_ser.serialize_field("scheduleList", v)?;
                }
                request::Params::ScheduleSet(v) => {
                    struct_ser.serialize_field("scheduleSet", v)?;
                }
                request::Params::ScheduleAct(v) => {
                    struct_ser.serialize_field("scheduleAct", v)?;
                }
                request::Params::ScheduleRuns(v) => {
                    struct_ser.serialize_field("scheduleRuns", v)?;
                }
                request::Params::ThreadAct(v) => {
                    struct_ser.serialize_field("threadAct", v)?;
                }
                request::Params::ThreadSetInbound(v) => {
                    struct_ser.serialize_field("threadSetInbound", v)?;
                }
                request::Params::NodeCalls(v) => {
                    struct_ser.serialize_field("nodeCalls", v)?;
                }
                request::Params::DeviceRegister(v) => {
                    struct_ser.serialize_field("deviceRegister", v)?;
                }
                request::Params::DeviceUnregister(v) => {
                    struct_ser.serialize_field("deviceUnregister", v)?;
                }
                request::Params::ProjectUpdate(v) => {
                    struct_ser.serialize_field("projectUpdate", v)?;
                }
                request::Params::LoginCode(v) => {
                    struct_ser.serialize_field("loginCode", v)?;
                }
                request::Params::PairJoin(v) => {
                    struct_ser.serialize_field("pairJoin", v)?;
                }
                request::Params::PairProve(v) => {
                    struct_ser.serialize_field("pairProve", v)?;
                }
                request::Params::DaemonHello(v) => {
                    struct_ser.serialize_field("daemonHello", v)?;
                }
                request::Params::Heartbeat(v) => {
                    struct_ser.serialize_field("heartbeat", v)?;
                }
                request::Params::RunAccept(v) => {
                    struct_ser.serialize_field("runAccept", v)?;
                }
                request::Params::RunEvents(v) => {
                    struct_ser.serialize_field("runEvents", v)?;
                }
                request::Params::RunFinish(v) => {
                    struct_ser.serialize_field("runFinish", v)?;
                }
                request::Params::ScreenFrame(v) => {
                    struct_ser.serialize_field("screenFrame", v)?;
                }
                request::Params::LeaseGet(v) => {
                    struct_ser.serialize_field("leaseGet", v)?;
                }
                request::Params::ApprovalAsk(v) => {
                    struct_ser.serialize_field("approvalAsk", v)?;
                }
                request::Params::UsageReport(v) => {
                    struct_ser.serialize_field("usageReport", v)?;
                }
                request::Params::AgentTool(v) => {
                    struct_ser.serialize_field("agentTool", v)?;
                }
                request::Params::GitCredentialGet(v) => {
                    struct_ser.serialize_field("gitCredentialGet", v)?;
                }
                request::Params::LoginReport(v) => {
                    struct_ser.serialize_field("loginReport", v)?;
                }
                request::Params::CapabilityResult(v) => {
                    struct_ser.serialize_field("capabilityResult", v)?;
                }
                request::Params::CoordHello(v) => {
                    struct_ser.serialize_field("coordHello", v)?;
                }
                request::Params::WakeDone(v) => {
                    struct_ser.serialize_field("wakeDone", v)?;
                }
                request::Params::CoordTool(v) => {
                    struct_ser.serialize_field("coordTool", v)?;
                }
                request::Params::CoordEvents(v) => {
                    struct_ser.serialize_field("coordEvents", v)?;
                }
            }
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Request {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "method",
            "idem",
            "subscribe",
            "unsubscribe",
            "project_create",
            "projectCreate",
            "project_list",
            "projectList",
            "chat_send",
            "chatSend",
            "thread_send",
            "threadSend",
            "thread_set_model",
            "threadSetModel",
            "thread_list",
            "threadList",
            "thread_get",
            "threadGet",
            "decision_answer",
            "decisionAnswer",
            "setup_code_create",
            "setupCodeCreate",
            "machine_list",
            "machineList",
            "machine_decide",
            "machineDecide",
            "approval_list",
            "approvalList",
            "approval_resolve",
            "approvalResolve",
            "credential_set",
            "credentialSet",
            "credential_list",
            "credentialList",
            "usage_list",
            "usageList",
            "screen_watch",
            "screenWatch",
            "screen_control",
            "screenControl",
            "screen_input",
            "screenInput",
            "settings_get",
            "settingsGet",
            "settings_set",
            "settingsSet",
            "repo_list",
            "repoList",
            "rule_list",
            "ruleList",
            "rule_delete",
            "ruleDelete",
            "credential_revoke",
            "credentialRevoke",
            "agent_list",
            "agentList",
            "agent_set",
            "agentSet",
            "agent_delete",
            "agentDelete",
            "output_list",
            "outputList",
            "schedule_list",
            "scheduleList",
            "schedule_set",
            "scheduleSet",
            "schedule_act",
            "scheduleAct",
            "schedule_runs",
            "scheduleRuns",
            "thread_act",
            "threadAct",
            "thread_set_inbound",
            "threadSetInbound",
            "node_calls",
            "nodeCalls",
            "device_register",
            "deviceRegister",
            "device_unregister",
            "deviceUnregister",
            "project_update",
            "projectUpdate",
            "login_code",
            "loginCode",
            "pair_join",
            "pairJoin",
            "pair_prove",
            "pairProve",
            "daemon_hello",
            "daemonHello",
            "heartbeat",
            "run_accept",
            "runAccept",
            "run_events",
            "runEvents",
            "run_finish",
            "runFinish",
            "screen_frame",
            "screenFrame",
            "lease_get",
            "leaseGet",
            "approval_ask",
            "approvalAsk",
            "usage_report",
            "usageReport",
            "agent_tool",
            "agentTool",
            "git_credential_get",
            "gitCredentialGet",
            "login_report",
            "loginReport",
            "capability_result",
            "capabilityResult",
            "coord_hello",
            "coordHello",
            "wake_done",
            "wakeDone",
            "coord_tool",
            "coordTool",
            "coord_events",
            "coordEvents",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Method,
            Idem,
            Subscribe,
            Unsubscribe,
            ProjectCreate,
            ProjectList,
            ChatSend,
            ThreadSend,
            ThreadSetModel,
            ThreadList,
            ThreadGet,
            DecisionAnswer,
            SetupCodeCreate,
            MachineList,
            MachineDecide,
            ApprovalList,
            ApprovalResolve,
            CredentialSet,
            CredentialList,
            UsageList,
            ScreenWatch,
            ScreenControl,
            ScreenInput,
            SettingsGet,
            SettingsSet,
            RepoList,
            RuleList,
            RuleDelete,
            CredentialRevoke,
            AgentList,
            AgentSet,
            AgentDelete,
            OutputList,
            ScheduleList,
            ScheduleSet,
            ScheduleAct,
            ScheduleRuns,
            ThreadAct,
            ThreadSetInbound,
            NodeCalls,
            DeviceRegister,
            DeviceUnregister,
            ProjectUpdate,
            LoginCode,
            PairJoin,
            PairProve,
            DaemonHello,
            Heartbeat,
            RunAccept,
            RunEvents,
            RunFinish,
            ScreenFrame,
            LeaseGet,
            ApprovalAsk,
            UsageReport,
            AgentTool,
            GitCredentialGet,
            LoginReport,
            CapabilityResult,
            CoordHello,
            WakeDone,
            CoordTool,
            CoordEvents,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "method" => Ok(GeneratedField::Method),
                            "idem" => Ok(GeneratedField::Idem),
                            "subscribe" => Ok(GeneratedField::Subscribe),
                            "unsubscribe" => Ok(GeneratedField::Unsubscribe),
                            "projectCreate" | "project_create" => Ok(GeneratedField::ProjectCreate),
                            "projectList" | "project_list" => Ok(GeneratedField::ProjectList),
                            "chatSend" | "chat_send" => Ok(GeneratedField::ChatSend),
                            "threadSend" | "thread_send" => Ok(GeneratedField::ThreadSend),
                            "threadSetModel" | "thread_set_model" => Ok(GeneratedField::ThreadSetModel),
                            "threadList" | "thread_list" => Ok(GeneratedField::ThreadList),
                            "threadGet" | "thread_get" => Ok(GeneratedField::ThreadGet),
                            "decisionAnswer" | "decision_answer" => Ok(GeneratedField::DecisionAnswer),
                            "setupCodeCreate" | "setup_code_create" => Ok(GeneratedField::SetupCodeCreate),
                            "machineList" | "machine_list" => Ok(GeneratedField::MachineList),
                            "machineDecide" | "machine_decide" => Ok(GeneratedField::MachineDecide),
                            "approvalList" | "approval_list" => Ok(GeneratedField::ApprovalList),
                            "approvalResolve" | "approval_resolve" => Ok(GeneratedField::ApprovalResolve),
                            "credentialSet" | "credential_set" => Ok(GeneratedField::CredentialSet),
                            "credentialList" | "credential_list" => Ok(GeneratedField::CredentialList),
                            "usageList" | "usage_list" => Ok(GeneratedField::UsageList),
                            "screenWatch" | "screen_watch" => Ok(GeneratedField::ScreenWatch),
                            "screenControl" | "screen_control" => Ok(GeneratedField::ScreenControl),
                            "screenInput" | "screen_input" => Ok(GeneratedField::ScreenInput),
                            "settingsGet" | "settings_get" => Ok(GeneratedField::SettingsGet),
                            "settingsSet" | "settings_set" => Ok(GeneratedField::SettingsSet),
                            "repoList" | "repo_list" => Ok(GeneratedField::RepoList),
                            "ruleList" | "rule_list" => Ok(GeneratedField::RuleList),
                            "ruleDelete" | "rule_delete" => Ok(GeneratedField::RuleDelete),
                            "credentialRevoke" | "credential_revoke" => Ok(GeneratedField::CredentialRevoke),
                            "agentList" | "agent_list" => Ok(GeneratedField::AgentList),
                            "agentSet" | "agent_set" => Ok(GeneratedField::AgentSet),
                            "agentDelete" | "agent_delete" => Ok(GeneratedField::AgentDelete),
                            "outputList" | "output_list" => Ok(GeneratedField::OutputList),
                            "scheduleList" | "schedule_list" => Ok(GeneratedField::ScheduleList),
                            "scheduleSet" | "schedule_set" => Ok(GeneratedField::ScheduleSet),
                            "scheduleAct" | "schedule_act" => Ok(GeneratedField::ScheduleAct),
                            "scheduleRuns" | "schedule_runs" => Ok(GeneratedField::ScheduleRuns),
                            "threadAct" | "thread_act" => Ok(GeneratedField::ThreadAct),
                            "threadSetInbound" | "thread_set_inbound" => Ok(GeneratedField::ThreadSetInbound),
                            "nodeCalls" | "node_calls" => Ok(GeneratedField::NodeCalls),
                            "deviceRegister" | "device_register" => Ok(GeneratedField::DeviceRegister),
                            "deviceUnregister" | "device_unregister" => Ok(GeneratedField::DeviceUnregister),
                            "projectUpdate" | "project_update" => Ok(GeneratedField::ProjectUpdate),
                            "loginCode" | "login_code" => Ok(GeneratedField::LoginCode),
                            "pairJoin" | "pair_join" => Ok(GeneratedField::PairJoin),
                            "pairProve" | "pair_prove" => Ok(GeneratedField::PairProve),
                            "daemonHello" | "daemon_hello" => Ok(GeneratedField::DaemonHello),
                            "heartbeat" => Ok(GeneratedField::Heartbeat),
                            "runAccept" | "run_accept" => Ok(GeneratedField::RunAccept),
                            "runEvents" | "run_events" => Ok(GeneratedField::RunEvents),
                            "runFinish" | "run_finish" => Ok(GeneratedField::RunFinish),
                            "screenFrame" | "screen_frame" => Ok(GeneratedField::ScreenFrame),
                            "leaseGet" | "lease_get" => Ok(GeneratedField::LeaseGet),
                            "approvalAsk" | "approval_ask" => Ok(GeneratedField::ApprovalAsk),
                            "usageReport" | "usage_report" => Ok(GeneratedField::UsageReport),
                            "agentTool" | "agent_tool" => Ok(GeneratedField::AgentTool),
                            "gitCredentialGet" | "git_credential_get" => Ok(GeneratedField::GitCredentialGet),
                            "loginReport" | "login_report" => Ok(GeneratedField::LoginReport),
                            "capabilityResult" | "capability_result" => Ok(GeneratedField::CapabilityResult),
                            "coordHello" | "coord_hello" => Ok(GeneratedField::CoordHello),
                            "wakeDone" | "wake_done" => Ok(GeneratedField::WakeDone),
                            "coordTool" | "coord_tool" => Ok(GeneratedField::CoordTool),
                            "coordEvents" | "coord_events" => Ok(GeneratedField::CoordEvents),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Request;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Request")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Request, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut method__ = None;
                let mut idem__ = None;
                let mut params__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Method => {
                            if method__.is_some() {
                                return Err(serde::de::Error::duplicate_field("method"));
                            }
                            method__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Idem => {
                            if idem__.is_some() {
                                return Err(serde::de::Error::duplicate_field("idem"));
                            }
                            idem__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Subscribe => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("subscribe"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::Subscribe)
;
                        }
                        GeneratedField::Unsubscribe => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("unsubscribe"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::Unsubscribe)
;
                        }
                        GeneratedField::ProjectCreate => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("projectCreate"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ProjectCreate)
;
                        }
                        GeneratedField::ProjectList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("projectList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ProjectList)
;
                        }
                        GeneratedField::ChatSend => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("chatSend"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ChatSend)
;
                        }
                        GeneratedField::ThreadSend => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadSend"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ThreadSend)
;
                        }
                        GeneratedField::ThreadSetModel => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadSetModel"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ThreadSetModel)
;
                        }
                        GeneratedField::ThreadList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ThreadList)
;
                        }
                        GeneratedField::ThreadGet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadGet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ThreadGet)
;
                        }
                        GeneratedField::DecisionAnswer => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("decisionAnswer"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::DecisionAnswer)
;
                        }
                        GeneratedField::SetupCodeCreate => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("setupCodeCreate"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::SetupCodeCreate)
;
                        }
                        GeneratedField::MachineList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machineList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::MachineList)
;
                        }
                        GeneratedField::MachineDecide => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machineDecide"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::MachineDecide)
;
                        }
                        GeneratedField::ApprovalList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ApprovalList)
;
                        }
                        GeneratedField::ApprovalResolve => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalResolve"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ApprovalResolve)
;
                        }
                        GeneratedField::CredentialSet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("credentialSet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::CredentialSet)
;
                        }
                        GeneratedField::CredentialList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("credentialList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::CredentialList)
;
                        }
                        GeneratedField::UsageList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usageList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::UsageList)
;
                        }
                        GeneratedField::ScreenWatch => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenWatch"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScreenWatch)
;
                        }
                        GeneratedField::ScreenControl => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenControl"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScreenControl)
;
                        }
                        GeneratedField::ScreenInput => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenInput"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScreenInput)
;
                        }
                        GeneratedField::SettingsGet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("settingsGet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::SettingsGet)
;
                        }
                        GeneratedField::SettingsSet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("settingsSet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::SettingsSet)
;
                        }
                        GeneratedField::RepoList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repoList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::RepoList)
;
                        }
                        GeneratedField::RuleList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("ruleList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::RuleList)
;
                        }
                        GeneratedField::RuleDelete => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("ruleDelete"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::RuleDelete)
;
                        }
                        GeneratedField::CredentialRevoke => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("credentialRevoke"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::CredentialRevoke)
;
                        }
                        GeneratedField::AgentList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agentList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::AgentList)
;
                        }
                        GeneratedField::AgentSet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agentSet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::AgentSet)
;
                        }
                        GeneratedField::AgentDelete => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agentDelete"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::AgentDelete)
;
                        }
                        GeneratedField::OutputList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::OutputList)
;
                        }
                        GeneratedField::ScheduleList => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scheduleList"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScheduleList)
;
                        }
                        GeneratedField::ScheduleSet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scheduleSet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScheduleSet)
;
                        }
                        GeneratedField::ScheduleAct => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scheduleAct"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScheduleAct)
;
                        }
                        GeneratedField::ScheduleRuns => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scheduleRuns"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScheduleRuns)
;
                        }
                        GeneratedField::ThreadAct => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadAct"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ThreadAct)
;
                        }
                        GeneratedField::ThreadSetInbound => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadSetInbound"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ThreadSetInbound)
;
                        }
                        GeneratedField::NodeCalls => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nodeCalls"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::NodeCalls)
;
                        }
                        GeneratedField::DeviceRegister => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("deviceRegister"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::DeviceRegister)
;
                        }
                        GeneratedField::DeviceUnregister => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("deviceUnregister"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::DeviceUnregister)
;
                        }
                        GeneratedField::ProjectUpdate => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("projectUpdate"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ProjectUpdate)
;
                        }
                        GeneratedField::LoginCode => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("loginCode"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::LoginCode)
;
                        }
                        GeneratedField::PairJoin => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pairJoin"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::PairJoin)
;
                        }
                        GeneratedField::PairProve => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pairProve"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::PairProve)
;
                        }
                        GeneratedField::DaemonHello => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("daemonHello"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::DaemonHello)
;
                        }
                        GeneratedField::Heartbeat => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("heartbeat"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::Heartbeat)
;
                        }
                        GeneratedField::RunAccept => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runAccept"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::RunAccept)
;
                        }
                        GeneratedField::RunEvents => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runEvents"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::RunEvents)
;
                        }
                        GeneratedField::RunFinish => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runFinish"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::RunFinish)
;
                        }
                        GeneratedField::ScreenFrame => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenFrame"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ScreenFrame)
;
                        }
                        GeneratedField::LeaseGet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("leaseGet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::LeaseGet)
;
                        }
                        GeneratedField::ApprovalAsk => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalAsk"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::ApprovalAsk)
;
                        }
                        GeneratedField::UsageReport => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usageReport"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::UsageReport)
;
                        }
                        GeneratedField::AgentTool => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agentTool"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::AgentTool)
;
                        }
                        GeneratedField::GitCredentialGet => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("gitCredentialGet"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::GitCredentialGet)
;
                        }
                        GeneratedField::LoginReport => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("loginReport"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::LoginReport)
;
                        }
                        GeneratedField::CapabilityResult => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("capabilityResult"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::CapabilityResult)
;
                        }
                        GeneratedField::CoordHello => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("coordHello"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::CoordHello)
;
                        }
                        GeneratedField::WakeDone => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("wakeDone"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::WakeDone)
;
                        }
                        GeneratedField::CoordTool => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("coordTool"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::CoordTool)
;
                        }
                        GeneratedField::CoordEvents => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("coordEvents"));
                            }
                            params__ = map_.next_value::<::std::option::Option<_>>()?.map(request::Params::CoordEvents)
;
                        }
                    }
                }
                Ok(Request {
                    id: id__.unwrap_or_default(),
                    method: method__.unwrap_or_default(),
                    idem: idem__.unwrap_or_default(),
                    params: params__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Request", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Response {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if self.ok {
            len += 1;
        }
        if self.error.is_some() {
            len += 1;
        }
        if self.result.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Response", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if self.ok {
            struct_ser.serialize_field("ok", &self.ok)?;
        }
        if let Some(v) = self.error.as_ref() {
            struct_ser.serialize_field("error", v)?;
        }
        if let Some(v) = self.result.as_ref() {
            match v {
                response::Result::Done(v) => {
                    struct_ser.serialize_field("done", v)?;
                }
                response::Result::Project(v) => {
                    struct_ser.serialize_field("project", v)?;
                }
                response::Result::Projects(v) => {
                    struct_ser.serialize_field("projects", v)?;
                }
                response::Result::Threads(v) => {
                    struct_ser.serialize_field("threads", v)?;
                }
                response::Result::ThreadDetail(v) => {
                    struct_ser.serialize_field("threadDetail", v)?;
                }
                response::Result::SetupCode(v) => {
                    struct_ser.serialize_field("setupCode", v)?;
                }
                response::Result::Machines(v) => {
                    struct_ser.serialize_field("machines", v)?;
                }
                response::Result::Approvals(v) => {
                    struct_ser.serialize_field("approvals", v)?;
                }
                response::Result::Credentials(v) => {
                    struct_ser.serialize_field("credentials", v)?;
                }
                response::Result::Usages(v) => {
                    struct_ser.serialize_field("usages", v)?;
                }
                response::Result::Accepted(v) => {
                    struct_ser.serialize_field("accepted", v)?;
                }
                response::Result::StreamEvents(v) => {
                    struct_ser.serialize_field("streamEvents", v)?;
                }
                response::Result::Settings(v) => {
                    struct_ser.serialize_field("settings", v)?;
                }
                response::Result::Repos(v) => {
                    struct_ser.serialize_field("repos", v)?;
                }
                response::Result::Rules(v) => {
                    struct_ser.serialize_field("rules", v)?;
                }
                response::Result::Agents(v) => {
                    struct_ser.serialize_field("agents", v)?;
                }
                response::Result::Outputs(v) => {
                    struct_ser.serialize_field("outputs", v)?;
                }
                response::Result::Schedules(v) => {
                    struct_ser.serialize_field("schedules", v)?;
                }
                response::Result::ScheduleHistory(v) => {
                    struct_ser.serialize_field("scheduleHistory", v)?;
                }
                response::Result::Schedule(v) => {
                    struct_ser.serialize_field("schedule", v)?;
                }
                response::Result::PairResult(v) => {
                    struct_ser.serialize_field("pairResult", v)?;
                }
                response::Result::Hello(v) => {
                    struct_ser.serialize_field("hello", v)?;
                }
                response::Result::RunEventsAck(v) => {
                    struct_ser.serialize_field("runEventsAck", v)?;
                }
                response::Result::Lease(v) => {
                    struct_ser.serialize_field("lease", v)?;
                }
                response::Result::ApprovalDecision(v) => {
                    struct_ser.serialize_field("approvalDecision", v)?;
                }
                response::Result::AgentToolResult(v) => {
                    struct_ser.serialize_field("agentToolResult", v)?;
                }
                response::Result::GitCredential(v) => {
                    struct_ser.serialize_field("gitCredential", v)?;
                }
                response::Result::ScreenLive(v) => {
                    struct_ser.serialize_field("screenLive", v)?;
                }
                response::Result::NodeCalls(v) => {
                    struct_ser.serialize_field("nodeCalls", v)?;
                }
                response::Result::CoordToolResult(v) => {
                    struct_ser.serialize_field("coordToolResult", v)?;
                }
            }
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Response {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "ok",
            "error",
            "done",
            "project",
            "projects",
            "threads",
            "thread_detail",
            "threadDetail",
            "setup_code",
            "setupCode",
            "machines",
            "approvals",
            "credentials",
            "usages",
            "accepted",
            "stream_events",
            "streamEvents",
            "settings",
            "repos",
            "rules",
            "agents",
            "outputs",
            "schedules",
            "schedule_history",
            "scheduleHistory",
            "schedule",
            "pair_result",
            "pairResult",
            "hello",
            "run_events_ack",
            "runEventsAck",
            "lease",
            "approval_decision",
            "approvalDecision",
            "agent_tool_result",
            "agentToolResult",
            "git_credential",
            "gitCredential",
            "screen_live",
            "screenLive",
            "node_calls",
            "nodeCalls",
            "coord_tool_result",
            "coordToolResult",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Ok,
            Error,
            Done,
            Project,
            Projects,
            Threads,
            ThreadDetail,
            SetupCode,
            Machines,
            Approvals,
            Credentials,
            Usages,
            Accepted,
            StreamEvents,
            Settings,
            Repos,
            Rules,
            Agents,
            Outputs,
            Schedules,
            ScheduleHistory,
            Schedule,
            PairResult,
            Hello,
            RunEventsAck,
            Lease,
            ApprovalDecision,
            AgentToolResult,
            GitCredential,
            ScreenLive,
            NodeCalls,
            CoordToolResult,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "ok" => Ok(GeneratedField::Ok),
                            "error" => Ok(GeneratedField::Error),
                            "done" => Ok(GeneratedField::Done),
                            "project" => Ok(GeneratedField::Project),
                            "projects" => Ok(GeneratedField::Projects),
                            "threads" => Ok(GeneratedField::Threads),
                            "threadDetail" | "thread_detail" => Ok(GeneratedField::ThreadDetail),
                            "setupCode" | "setup_code" => Ok(GeneratedField::SetupCode),
                            "machines" => Ok(GeneratedField::Machines),
                            "approvals" => Ok(GeneratedField::Approvals),
                            "credentials" => Ok(GeneratedField::Credentials),
                            "usages" => Ok(GeneratedField::Usages),
                            "accepted" => Ok(GeneratedField::Accepted),
                            "streamEvents" | "stream_events" => Ok(GeneratedField::StreamEvents),
                            "settings" => Ok(GeneratedField::Settings),
                            "repos" => Ok(GeneratedField::Repos),
                            "rules" => Ok(GeneratedField::Rules),
                            "agents" => Ok(GeneratedField::Agents),
                            "outputs" => Ok(GeneratedField::Outputs),
                            "schedules" => Ok(GeneratedField::Schedules),
                            "scheduleHistory" | "schedule_history" => Ok(GeneratedField::ScheduleHistory),
                            "schedule" => Ok(GeneratedField::Schedule),
                            "pairResult" | "pair_result" => Ok(GeneratedField::PairResult),
                            "hello" => Ok(GeneratedField::Hello),
                            "runEventsAck" | "run_events_ack" => Ok(GeneratedField::RunEventsAck),
                            "lease" => Ok(GeneratedField::Lease),
                            "approvalDecision" | "approval_decision" => Ok(GeneratedField::ApprovalDecision),
                            "agentToolResult" | "agent_tool_result" => Ok(GeneratedField::AgentToolResult),
                            "gitCredential" | "git_credential" => Ok(GeneratedField::GitCredential),
                            "screenLive" | "screen_live" => Ok(GeneratedField::ScreenLive),
                            "nodeCalls" | "node_calls" => Ok(GeneratedField::NodeCalls),
                            "coordToolResult" | "coord_tool_result" => Ok(GeneratedField::CoordToolResult),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Response;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Response")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Response, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut ok__ = None;
                let mut error__ = None;
                let mut result__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Ok => {
                            if ok__.is_some() {
                                return Err(serde::de::Error::duplicate_field("ok"));
                            }
                            ok__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Error => {
                            if error__.is_some() {
                                return Err(serde::de::Error::duplicate_field("error"));
                            }
                            error__ = map_.next_value()?;
                        }
                        GeneratedField::Done => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("done"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Done)
;
                        }
                        GeneratedField::Project => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Project)
;
                        }
                        GeneratedField::Projects => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("projects"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Projects)
;
                        }
                        GeneratedField::Threads => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threads"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Threads)
;
                        }
                        GeneratedField::ThreadDetail => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadDetail"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::ThreadDetail)
;
                        }
                        GeneratedField::SetupCode => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("setupCode"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::SetupCode)
;
                        }
                        GeneratedField::Machines => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machines"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Machines)
;
                        }
                        GeneratedField::Approvals => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvals"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Approvals)
;
                        }
                        GeneratedField::Credentials => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("credentials"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Credentials)
;
                        }
                        GeneratedField::Usages => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usages"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Usages)
;
                        }
                        GeneratedField::Accepted => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("accepted"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Accepted)
;
                        }
                        GeneratedField::StreamEvents => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("streamEvents"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::StreamEvents)
;
                        }
                        GeneratedField::Settings => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("settings"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Settings)
;
                        }
                        GeneratedField::Repos => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("repos"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Repos)
;
                        }
                        GeneratedField::Rules => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rules"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Rules)
;
                        }
                        GeneratedField::Agents => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agents"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Agents)
;
                        }
                        GeneratedField::Outputs => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputs"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Outputs)
;
                        }
                        GeneratedField::Schedules => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("schedules"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Schedules)
;
                        }
                        GeneratedField::ScheduleHistory => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scheduleHistory"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::ScheduleHistory)
;
                        }
                        GeneratedField::Schedule => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("schedule"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Schedule)
;
                        }
                        GeneratedField::PairResult => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pairResult"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::PairResult)
;
                        }
                        GeneratedField::Hello => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("hello"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Hello)
;
                        }
                        GeneratedField::RunEventsAck => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runEventsAck"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::RunEventsAck)
;
                        }
                        GeneratedField::Lease => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("lease"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::Lease)
;
                        }
                        GeneratedField::ApprovalDecision => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalDecision"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::ApprovalDecision)
;
                        }
                        GeneratedField::AgentToolResult => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agentToolResult"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::AgentToolResult)
;
                        }
                        GeneratedField::GitCredential => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("gitCredential"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::GitCredential)
;
                        }
                        GeneratedField::ScreenLive => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screenLive"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::ScreenLive)
;
                        }
                        GeneratedField::NodeCalls => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nodeCalls"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::NodeCalls)
;
                        }
                        GeneratedField::CoordToolResult => {
                            if result__.is_some() {
                                return Err(serde::de::Error::duplicate_field("coordToolResult"));
                            }
                            result__ = map_.next_value::<::std::option::Option<_>>()?.map(response::Result::CoordToolResult)
;
                        }
                    }
                }
                Ok(Response {
                    id: id__.unwrap_or_default(),
                    ok: ok__.unwrap_or_default(),
                    error: error__,
                    result: result__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Response", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RuleDelete {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RuleDelete", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RuleDelete {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RuleDelete;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RuleDelete")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RuleDelete, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RuleDelete {
                    id: id__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RuleDelete", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RuleInfo {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.pattern.is_empty() {
            len += 1;
        }
        if !self.action.is_empty() {
            len += 1;
        }
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.project.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if !self.created_by.is_empty() {
            len += 1;
        }
        if self.created_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RuleInfo", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.pattern.is_empty() {
            struct_ser.serialize_field("pattern", &self.pattern)?;
        }
        if !self.action.is_empty() {
            struct_ser.serialize_field("action", &self.action)?;
        }
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if !self.created_by.is_empty() {
            struct_ser.serialize_field("createdBy", &self.created_by)?;
        }
        if self.created_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("createdMs", ToString::to_string(&self.created_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RuleInfo {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "pattern",
            "action",
            "harness",
            "env",
            "project",
            "expires_ms",
            "expiresMs",
            "created_by",
            "createdBy",
            "created_ms",
            "createdMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Pattern,
            Action,
            Harness,
            Env,
            Project,
            ExpiresMs,
            CreatedBy,
            CreatedMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "pattern" => Ok(GeneratedField::Pattern),
                            "action" => Ok(GeneratedField::Action),
                            "harness" => Ok(GeneratedField::Harness),
                            "env" => Ok(GeneratedField::Env),
                            "project" => Ok(GeneratedField::Project),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "createdBy" | "created_by" => Ok(GeneratedField::CreatedBy),
                            "createdMs" | "created_ms" => Ok(GeneratedField::CreatedMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RuleInfo;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RuleInfo")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RuleInfo, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut pattern__ = None;
                let mut action__ = None;
                let mut harness__ = None;
                let mut env__ = None;
                let mut project__ = None;
                let mut expires_ms__ = None;
                let mut created_by__ = None;
                let mut created_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Pattern => {
                            if pattern__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pattern"));
                            }
                            pattern__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Action => {
                            if action__.is_some() {
                                return Err(serde::de::Error::duplicate_field("action"));
                            }
                            action__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::CreatedBy => {
                            if created_by__.is_some() {
                                return Err(serde::de::Error::duplicate_field("createdBy"));
                            }
                            created_by__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CreatedMs => {
                            if created_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("createdMs"));
                            }
                            created_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(RuleInfo {
                    id: id__.unwrap_or_default(),
                    pattern: pattern__.unwrap_or_default(),
                    action: action__.unwrap_or_default(),
                    harness: harness__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    project: project__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    created_by: created_by__.unwrap_or_default(),
                    created_ms: created_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RuleInfo", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RuleList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.RuleList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RuleList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RuleList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RuleList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RuleList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(RuleList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RuleList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Rules {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.rules.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Rules", len)?;
        if !self.rules.is_empty() {
            struct_ser.serialize_field("rules", &self.rules)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Rules {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "rules",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Rules,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "rules" => Ok(GeneratedField::Rules),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Rules;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Rules")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Rules, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut rules__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Rules => {
                            if rules__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rules"));
                            }
                            rules__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Rules {
                    rules: rules__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Rules", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Run {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.machine.is_empty() {
            len += 1;
        }
        if !self.machine_name.is_empty() {
            len += 1;
        }
        if !self.state.is_empty() {
            len += 1;
        }
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        if self.started_ms != 0 {
            len += 1;
        }
        if self.ended_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Run", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.machine.is_empty() {
            struct_ser.serialize_field("machine", &self.machine)?;
        }
        if !self.machine_name.is_empty() {
            struct_ser.serialize_field("machineName", &self.machine_name)?;
        }
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        if self.started_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("startedMs", ToString::to_string(&self.started_ms).as_str())?;
        }
        if self.ended_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("endedMs", ToString::to_string(&self.ended_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Run {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "thread",
            "machine",
            "machine_name",
            "machineName",
            "state",
            "harness",
            "model",
            "started_ms",
            "startedMs",
            "ended_ms",
            "endedMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Thread,
            Machine,
            MachineName,
            State,
            Harness,
            Model,
            StartedMs,
            EndedMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "thread" => Ok(GeneratedField::Thread),
                            "machine" => Ok(GeneratedField::Machine),
                            "machineName" | "machine_name" => Ok(GeneratedField::MachineName),
                            "state" => Ok(GeneratedField::State),
                            "harness" => Ok(GeneratedField::Harness),
                            "model" => Ok(GeneratedField::Model),
                            "startedMs" | "started_ms" => Ok(GeneratedField::StartedMs),
                            "endedMs" | "ended_ms" => Ok(GeneratedField::EndedMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Run;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Run")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Run, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut thread__ = None;
                let mut machine__ = None;
                let mut machine_name__ = None;
                let mut state__ = None;
                let mut harness__ = None;
                let mut model__ = None;
                let mut started_ms__ = None;
                let mut ended_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MachineName => {
                            if machine_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machineName"));
                            }
                            machine_name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                        GeneratedField::StartedMs => {
                            if started_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("startedMs"));
                            }
                            started_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::EndedMs => {
                            if ended_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("endedMs"));
                            }
                            ended_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(Run {
                    id: id__.unwrap_or_default(),
                    thread: thread__.unwrap_or_default(),
                    machine: machine__.unwrap_or_default(),
                    machine_name: machine_name__.unwrap_or_default(),
                    state: state__.unwrap_or_default(),
                    harness: harness__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                    started_ms: started_ms__.unwrap_or_default(),
                    ended_ms: ended_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Run", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunAccept {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.native_session.is_empty() {
            len += 1;
        }
        if !self.restore_error.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunAccept", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.native_session.is_empty() {
            struct_ser.serialize_field("nativeSession", &self.native_session)?;
        }
        if !self.restore_error.is_empty() {
            struct_ser.serialize_field("restoreError", &self.restore_error)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunAccept {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "native_session",
            "nativeSession",
            "restore_error",
            "restoreError",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            NativeSession,
            RestoreError,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "nativeSession" | "native_session" => Ok(GeneratedField::NativeSession),
                            "restoreError" | "restore_error" => Ok(GeneratedField::RestoreError),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunAccept;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunAccept")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunAccept, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut native_session__ = None;
                let mut restore_error__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::NativeSession => {
                            if native_session__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nativeSession"));
                            }
                            native_session__ = Some(map_.next_value()?);
                        }
                        GeneratedField::RestoreError => {
                            if restore_error__.is_some() {
                                return Err(serde::de::Error::duplicate_field("restoreError"));
                            }
                            restore_error__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunAccept {
                    run: run__.unwrap_or_default(),
                    native_session: native_session__.unwrap_or_default(),
                    restore_error: restore_error__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunAccept", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunAssigned {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.run.is_some() {
            len += 1;
        }
        if self.thread.is_some() {
            len += 1;
        }
        if !self.prompt.is_empty() {
            len += 1;
        }
        if !self.resume_session.is_empty() {
            len += 1;
        }
        if !self.task_token.is_empty() {
            len += 1;
        }
        if !self.project_instructions.is_empty() {
            len += 1;
        }
        if self.timeout_s != 0 {
            len += 1;
        }
        if self.sandbox {
            len += 1;
        }
        if self.checkpoint.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunAssigned", len)?;
        if let Some(v) = self.run.as_ref() {
            struct_ser.serialize_field("run", v)?;
        }
        if let Some(v) = self.thread.as_ref() {
            struct_ser.serialize_field("thread", v)?;
        }
        if !self.prompt.is_empty() {
            struct_ser.serialize_field("prompt", &self.prompt)?;
        }
        if !self.resume_session.is_empty() {
            struct_ser.serialize_field("resumeSession", &self.resume_session)?;
        }
        if !self.task_token.is_empty() {
            struct_ser.serialize_field("taskToken", &self.task_token)?;
        }
        if !self.project_instructions.is_empty() {
            struct_ser.serialize_field("projectInstructions", &self.project_instructions)?;
        }
        if self.timeout_s != 0 {
            struct_ser.serialize_field("timeoutS", &self.timeout_s)?;
        }
        if self.sandbox {
            struct_ser.serialize_field("sandbox", &self.sandbox)?;
        }
        if let Some(v) = self.checkpoint.as_ref() {
            struct_ser.serialize_field("checkpoint", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunAssigned {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "thread",
            "prompt",
            "resume_session",
            "resumeSession",
            "task_token",
            "taskToken",
            "project_instructions",
            "projectInstructions",
            "timeout_s",
            "timeoutS",
            "sandbox",
            "checkpoint",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Thread,
            Prompt,
            ResumeSession,
            TaskToken,
            ProjectInstructions,
            TimeoutS,
            Sandbox,
            Checkpoint,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "thread" => Ok(GeneratedField::Thread),
                            "prompt" => Ok(GeneratedField::Prompt),
                            "resumeSession" | "resume_session" => Ok(GeneratedField::ResumeSession),
                            "taskToken" | "task_token" => Ok(GeneratedField::TaskToken),
                            "projectInstructions" | "project_instructions" => Ok(GeneratedField::ProjectInstructions),
                            "timeoutS" | "timeout_s" => Ok(GeneratedField::TimeoutS),
                            "sandbox" => Ok(GeneratedField::Sandbox),
                            "checkpoint" => Ok(GeneratedField::Checkpoint),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunAssigned;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunAssigned")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunAssigned, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut thread__ = None;
                let mut prompt__ = None;
                let mut resume_session__ = None;
                let mut task_token__ = None;
                let mut project_instructions__ = None;
                let mut timeout_s__ = None;
                let mut sandbox__ = None;
                let mut checkpoint__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = map_.next_value()?;
                        }
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = map_.next_value()?;
                        }
                        GeneratedField::Prompt => {
                            if prompt__.is_some() {
                                return Err(serde::de::Error::duplicate_field("prompt"));
                            }
                            prompt__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ResumeSession => {
                            if resume_session__.is_some() {
                                return Err(serde::de::Error::duplicate_field("resumeSession"));
                            }
                            resume_session__ = Some(map_.next_value()?);
                        }
                        GeneratedField::TaskToken => {
                            if task_token__.is_some() {
                                return Err(serde::de::Error::duplicate_field("taskToken"));
                            }
                            task_token__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ProjectInstructions => {
                            if project_instructions__.is_some() {
                                return Err(serde::de::Error::duplicate_field("projectInstructions"));
                            }
                            project_instructions__ = Some(map_.next_value()?);
                        }
                        GeneratedField::TimeoutS => {
                            if timeout_s__.is_some() {
                                return Err(serde::de::Error::duplicate_field("timeoutS"));
                            }
                            timeout_s__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Sandbox => {
                            if sandbox__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sandbox"));
                            }
                            sandbox__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Checkpoint => {
                            if checkpoint__.is_some() {
                                return Err(serde::de::Error::duplicate_field("checkpoint"));
                            }
                            checkpoint__ = map_.next_value()?;
                        }
                    }
                }
                Ok(RunAssigned {
                    run: run__,
                    thread: thread__,
                    prompt: prompt__.unwrap_or_default(),
                    resume_session: resume_session__.unwrap_or_default(),
                    task_token: task_token__.unwrap_or_default(),
                    project_instructions: project_instructions__.unwrap_or_default(),
                    timeout_s: timeout_s__.unwrap_or_default(),
                    sandbox: sandbox__.unwrap_or_default(),
                    checkpoint: checkpoint__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunAssigned", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunCancel {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.reason.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunCancel", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.reason.is_empty() {
            struct_ser.serialize_field("reason", &self.reason)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunCancel {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "reason",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Reason,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "reason" => Ok(GeneratedField::Reason),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunCancel;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunCancel")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunCancel, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut reason__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Reason => {
                            if reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reason"));
                            }
                            reason__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunCancel {
                    run: run__.unwrap_or_default(),
                    reason: reason__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunCancel", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunEvents {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if self.first_dseq != 0 {
            len += 1;
        }
        if !self.events.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunEvents", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if self.first_dseq != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("firstDseq", ToString::to_string(&self.first_dseq).as_str())?;
        }
        if !self.events.is_empty() {
            struct_ser.serialize_field("events", &self.events)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunEvents {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "first_dseq",
            "firstDseq",
            "events",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            FirstDseq,
            Events,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "firstDseq" | "first_dseq" => Ok(GeneratedField::FirstDseq),
                            "events" => Ok(GeneratedField::Events),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunEvents;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunEvents")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunEvents, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut first_dseq__ = None;
                let mut events__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::FirstDseq => {
                            if first_dseq__.is_some() {
                                return Err(serde::de::Error::duplicate_field("firstDseq"));
                            }
                            first_dseq__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Events => {
                            if events__.is_some() {
                                return Err(serde::de::Error::duplicate_field("events"));
                            }
                            events__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunEvents {
                    run: run__.unwrap_or_default(),
                    first_dseq: first_dseq__.unwrap_or_default(),
                    events: events__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunEvents", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunEventsAck {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.upto_dseq != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunEventsAck", len)?;
        if self.upto_dseq != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("uptoDseq", ToString::to_string(&self.upto_dseq).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunEventsAck {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "upto_dseq",
            "uptoDseq",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            UptoDseq,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "uptoDseq" | "upto_dseq" => Ok(GeneratedField::UptoDseq),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunEventsAck;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunEventsAck")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunEventsAck, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut upto_dseq__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::UptoDseq => {
                            if upto_dseq__.is_some() {
                                return Err(serde::de::Error::duplicate_field("uptoDseq"));
                            }
                            upto_dseq__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(RunEventsAck {
                    upto_dseq: upto_dseq__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunEventsAck", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunFinish {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.state.is_empty() {
            len += 1;
        }
        if !self.summary.is_empty() {
            len += 1;
        }
        if !self.outputs.is_empty() {
            len += 1;
        }
        if !self.native_session.is_empty() {
            len += 1;
        }
        if !self.error.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunFinish", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        if !self.summary.is_empty() {
            struct_ser.serialize_field("summary", &self.summary)?;
        }
        if !self.outputs.is_empty() {
            struct_ser.serialize_field("outputs", &self.outputs)?;
        }
        if !self.native_session.is_empty() {
            struct_ser.serialize_field("nativeSession", &self.native_session)?;
        }
        if !self.error.is_empty() {
            struct_ser.serialize_field("error", &self.error)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunFinish {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "state",
            "summary",
            "outputs",
            "native_session",
            "nativeSession",
            "error",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            State,
            Summary,
            Outputs,
            NativeSession,
            Error,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "state" => Ok(GeneratedField::State),
                            "summary" => Ok(GeneratedField::Summary),
                            "outputs" => Ok(GeneratedField::Outputs),
                            "nativeSession" | "native_session" => Ok(GeneratedField::NativeSession),
                            "error" => Ok(GeneratedField::Error),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunFinish;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunFinish")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunFinish, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut state__ = None;
                let mut summary__ = None;
                let mut outputs__ = None;
                let mut native_session__ = None;
                let mut error__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Summary => {
                            if summary__.is_some() {
                                return Err(serde::de::Error::duplicate_field("summary"));
                            }
                            summary__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Outputs => {
                            if outputs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputs"));
                            }
                            outputs__ = Some(map_.next_value()?);
                        }
                        GeneratedField::NativeSession => {
                            if native_session__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nativeSession"));
                            }
                            native_session__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Error => {
                            if error__.is_some() {
                                return Err(serde::de::Error::duplicate_field("error"));
                            }
                            error__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunFinish {
                    run: run__.unwrap_or_default(),
                    state: state__.unwrap_or_default(),
                    summary: summary__.unwrap_or_default(),
                    outputs: outputs__.unwrap_or_default(),
                    native_session: native_session__.unwrap_or_default(),
                    error: error__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunFinish", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunInput {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.trust.is_empty() {
            len += 1;
        }
        if self.steer {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunInput", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.trust.is_empty() {
            struct_ser.serialize_field("trust", &self.trust)?;
        }
        if self.steer {
            struct_ser.serialize_field("steer", &self.steer)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunInput {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "text",
            "trust",
            "steer",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Text,
            Trust,
            Steer,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "text" => Ok(GeneratedField::Text),
                            "trust" => Ok(GeneratedField::Trust),
                            "steer" => Ok(GeneratedField::Steer),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunInput;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunInput")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunInput, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut text__ = None;
                let mut trust__ = None;
                let mut steer__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Trust => {
                            if trust__.is_some() {
                                return Err(serde::de::Error::duplicate_field("trust"));
                            }
                            trust__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Steer => {
                            if steer__.is_some() {
                                return Err(serde::de::Error::duplicate_field("steer"));
                            }
                            steer__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunInput {
                    run: run__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                    trust: trust__.unwrap_or_default(),
                    steer: steer__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunInput", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunMoved {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.from.is_some() {
            len += 1;
        }
        if self.to.is_some() {
            len += 1;
        }
        if !self.reason.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunMoved", len)?;
        if let Some(v) = self.from.as_ref() {
            struct_ser.serialize_field("from", v)?;
        }
        if let Some(v) = self.to.as_ref() {
            struct_ser.serialize_field("to", v)?;
        }
        if !self.reason.is_empty() {
            struct_ser.serialize_field("reason", &self.reason)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunMoved {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "from",
            "to",
            "reason",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            From,
            To,
            Reason,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "from" => Ok(GeneratedField::From),
                            "to" => Ok(GeneratedField::To),
                            "reason" => Ok(GeneratedField::Reason),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunMoved;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunMoved")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunMoved, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut from__ = None;
                let mut to__ = None;
                let mut reason__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::From => {
                            if from__.is_some() {
                                return Err(serde::de::Error::duplicate_field("from"));
                            }
                            from__ = map_.next_value()?;
                        }
                        GeneratedField::To => {
                            if to__.is_some() {
                                return Err(serde::de::Error::duplicate_field("to"));
                            }
                            to__ = map_.next_value()?;
                        }
                        GeneratedField::Reason => {
                            if reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reason"));
                            }
                            reason__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunMoved {
                    from: from__,
                    to: to__,
                    reason: reason__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunMoved", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunPlaced {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.run.is_some() {
            len += 1;
        }
        if !self.reason.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunPlaced", len)?;
        if let Some(v) = self.run.as_ref() {
            struct_ser.serialize_field("run", v)?;
        }
        if !self.reason.is_empty() {
            struct_ser.serialize_field("reason", &self.reason)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunPlaced {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "reason",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Reason,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "reason" => Ok(GeneratedField::Reason),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunPlaced;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunPlaced")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunPlaced, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut reason__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = map_.next_value()?;
                        }
                        GeneratedField::Reason => {
                            if reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reason"));
                            }
                            reason__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunPlaced {
                    run: run__,
                    reason: reason__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunPlaced", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunPushBranch {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.branch.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunPushBranch", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.branch.is_empty() {
            struct_ser.serialize_field("branch", &self.branch)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunPushBranch {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "branch",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Branch,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "branch" => Ok(GeneratedField::Branch),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunPushBranch;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunPushBranch")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunPushBranch, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut branch__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Branch => {
                            if branch__.is_some() {
                                return Err(serde::de::Error::duplicate_field("branch"));
                            }
                            branch__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunPushBranch {
                    run: run__.unwrap_or_default(),
                    branch: branch__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunPushBranch", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for RunSetModel {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.RunSetModel", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for RunSetModel {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "model",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Model,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "model" => Ok(GeneratedField::Model),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = RunSetModel;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.RunSetModel")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<RunSetModel, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut model__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(RunSetModel {
                    run: run__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.RunSetModel", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Schedule {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.project.is_empty() {
            len += 1;
        }
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.cron.is_empty() {
            len += 1;
        }
        if !self.every.is_empty() {
            len += 1;
        }
        if self.at_ms != 0 {
            len += 1;
        }
        if !self.tz.is_empty() {
            len += 1;
        }
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.goal.is_empty() {
            len += 1;
        }
        if self.timeout_s != 0 {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        if !self.machine.is_empty() {
            len += 1;
        }
        if !self.secrets.is_empty() {
            len += 1;
        }
        if !self.egress.is_empty() {
            len += 1;
        }
        if !self.commands.is_empty() {
            len += 1;
        }
        if !self.overlap.is_empty() {
            len += 1;
        }
        if !self.catchup.is_empty() {
            len += 1;
        }
        if self.retries != 0 {
            len += 1;
        }
        if !self.notify.is_empty() {
            len += 1;
        }
        if !self.state.is_empty() {
            len += 1;
        }
        if !self.created_by.is_empty() {
            len += 1;
        }
        if !self.approved_by.is_empty() {
            len += 1;
        }
        if self.next_run_ms != 0 {
            len += 1;
        }
        if !self.last_state.is_empty() {
            len += 1;
        }
        if self.last_run_ms != 0 {
            len += 1;
        }
        if !self.label.is_empty() {
            len += 1;
        }
        if !self.runtime.is_empty() {
            len += 1;
        }
        if !self.recent.is_empty() {
            len += 1;
        }
        if !self.upcoming_ms.is_empty() {
            len += 1;
        }
        if self.paused_ms != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Schedule", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.cron.is_empty() {
            struct_ser.serialize_field("cron", &self.cron)?;
        }
        if !self.every.is_empty() {
            struct_ser.serialize_field("every", &self.every)?;
        }
        if self.at_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("atMs", ToString::to_string(&self.at_ms).as_str())?;
        }
        if !self.tz.is_empty() {
            struct_ser.serialize_field("tz", &self.tz)?;
        }
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.goal.is_empty() {
            struct_ser.serialize_field("goal", &self.goal)?;
        }
        if self.timeout_s != 0 {
            struct_ser.serialize_field("timeoutS", &self.timeout_s)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        if !self.machine.is_empty() {
            struct_ser.serialize_field("machine", &self.machine)?;
        }
        if !self.secrets.is_empty() {
            struct_ser.serialize_field("secrets", &self.secrets)?;
        }
        if !self.egress.is_empty() {
            struct_ser.serialize_field("egress", &self.egress)?;
        }
        if !self.commands.is_empty() {
            struct_ser.serialize_field("commands", &self.commands)?;
        }
        if !self.overlap.is_empty() {
            struct_ser.serialize_field("overlap", &self.overlap)?;
        }
        if !self.catchup.is_empty() {
            struct_ser.serialize_field("catchup", &self.catchup)?;
        }
        if self.retries != 0 {
            struct_ser.serialize_field("retries", &self.retries)?;
        }
        if !self.notify.is_empty() {
            struct_ser.serialize_field("notify", &self.notify)?;
        }
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        if !self.created_by.is_empty() {
            struct_ser.serialize_field("createdBy", &self.created_by)?;
        }
        if !self.approved_by.is_empty() {
            struct_ser.serialize_field("approvedBy", &self.approved_by)?;
        }
        if self.next_run_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("nextRunMs", ToString::to_string(&self.next_run_ms).as_str())?;
        }
        if !self.last_state.is_empty() {
            struct_ser.serialize_field("lastState", &self.last_state)?;
        }
        if self.last_run_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("lastRunMs", ToString::to_string(&self.last_run_ms).as_str())?;
        }
        if !self.label.is_empty() {
            struct_ser.serialize_field("label", &self.label)?;
        }
        if !self.runtime.is_empty() {
            struct_ser.serialize_field("runtime", &self.runtime)?;
        }
        if !self.recent.is_empty() {
            struct_ser.serialize_field("recent", &self.recent)?;
        }
        if !self.upcoming_ms.is_empty() {
            struct_ser.serialize_field("upcomingMs", &self.upcoming_ms.iter().map(ToString::to_string).collect::<Vec<_>>())?;
        }
        if self.paused_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("pausedMs", ToString::to_string(&self.paused_ms).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Schedule {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "project",
            "name",
            "cron",
            "every",
            "at_ms",
            "atMs",
            "tz",
            "kind",
            "run",
            "goal",
            "timeout_s",
            "timeoutS",
            "env",
            "machine",
            "secrets",
            "egress",
            "commands",
            "overlap",
            "catchup",
            "retries",
            "notify",
            "state",
            "created_by",
            "createdBy",
            "approved_by",
            "approvedBy",
            "next_run_ms",
            "nextRunMs",
            "last_state",
            "lastState",
            "last_run_ms",
            "lastRunMs",
            "label",
            "runtime",
            "recent",
            "upcoming_ms",
            "upcomingMs",
            "paused_ms",
            "pausedMs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Project,
            Name,
            Cron,
            Every,
            AtMs,
            Tz,
            Kind,
            Run,
            Goal,
            TimeoutS,
            Env,
            Machine,
            Secrets,
            Egress,
            Commands,
            Overlap,
            Catchup,
            Retries,
            Notify,
            State,
            CreatedBy,
            ApprovedBy,
            NextRunMs,
            LastState,
            LastRunMs,
            Label,
            Runtime,
            Recent,
            UpcomingMs,
            PausedMs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "project" => Ok(GeneratedField::Project),
                            "name" => Ok(GeneratedField::Name),
                            "cron" => Ok(GeneratedField::Cron),
                            "every" => Ok(GeneratedField::Every),
                            "atMs" | "at_ms" => Ok(GeneratedField::AtMs),
                            "tz" => Ok(GeneratedField::Tz),
                            "kind" => Ok(GeneratedField::Kind),
                            "run" => Ok(GeneratedField::Run),
                            "goal" => Ok(GeneratedField::Goal),
                            "timeoutS" | "timeout_s" => Ok(GeneratedField::TimeoutS),
                            "env" => Ok(GeneratedField::Env),
                            "machine" => Ok(GeneratedField::Machine),
                            "secrets" => Ok(GeneratedField::Secrets),
                            "egress" => Ok(GeneratedField::Egress),
                            "commands" => Ok(GeneratedField::Commands),
                            "overlap" => Ok(GeneratedField::Overlap),
                            "catchup" => Ok(GeneratedField::Catchup),
                            "retries" => Ok(GeneratedField::Retries),
                            "notify" => Ok(GeneratedField::Notify),
                            "state" => Ok(GeneratedField::State),
                            "createdBy" | "created_by" => Ok(GeneratedField::CreatedBy),
                            "approvedBy" | "approved_by" => Ok(GeneratedField::ApprovedBy),
                            "nextRunMs" | "next_run_ms" => Ok(GeneratedField::NextRunMs),
                            "lastState" | "last_state" => Ok(GeneratedField::LastState),
                            "lastRunMs" | "last_run_ms" => Ok(GeneratedField::LastRunMs),
                            "label" => Ok(GeneratedField::Label),
                            "runtime" => Ok(GeneratedField::Runtime),
                            "recent" => Ok(GeneratedField::Recent),
                            "upcomingMs" | "upcoming_ms" => Ok(GeneratedField::UpcomingMs),
                            "pausedMs" | "paused_ms" => Ok(GeneratedField::PausedMs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Schedule;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Schedule")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Schedule, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut project__ = None;
                let mut name__ = None;
                let mut cron__ = None;
                let mut every__ = None;
                let mut at_ms__ = None;
                let mut tz__ = None;
                let mut kind__ = None;
                let mut run__ = None;
                let mut goal__ = None;
                let mut timeout_s__ = None;
                let mut env__ = None;
                let mut machine__ = None;
                let mut secrets__ = None;
                let mut egress__ = None;
                let mut commands__ = None;
                let mut overlap__ = None;
                let mut catchup__ = None;
                let mut retries__ = None;
                let mut notify__ = None;
                let mut state__ = None;
                let mut created_by__ = None;
                let mut approved_by__ = None;
                let mut next_run_ms__ = None;
                let mut last_state__ = None;
                let mut last_run_ms__ = None;
                let mut label__ = None;
                let mut runtime__ = None;
                let mut recent__ = None;
                let mut upcoming_ms__ = None;
                let mut paused_ms__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Cron => {
                            if cron__.is_some() {
                                return Err(serde::de::Error::duplicate_field("cron"));
                            }
                            cron__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Every => {
                            if every__.is_some() {
                                return Err(serde::de::Error::duplicate_field("every"));
                            }
                            every__ = Some(map_.next_value()?);
                        }
                        GeneratedField::AtMs => {
                            if at_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("atMs"));
                            }
                            at_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Tz => {
                            if tz__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tz"));
                            }
                            tz__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Goal => {
                            if goal__.is_some() {
                                return Err(serde::de::Error::duplicate_field("goal"));
                            }
                            goal__ = Some(map_.next_value()?);
                        }
                        GeneratedField::TimeoutS => {
                            if timeout_s__.is_some() {
                                return Err(serde::de::Error::duplicate_field("timeoutS"));
                            }
                            timeout_s__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Machine => {
                            if machine__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machine"));
                            }
                            machine__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Secrets => {
                            if secrets__.is_some() {
                                return Err(serde::de::Error::duplicate_field("secrets"));
                            }
                            secrets__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Egress => {
                            if egress__.is_some() {
                                return Err(serde::de::Error::duplicate_field("egress"));
                            }
                            egress__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Commands => {
                            if commands__.is_some() {
                                return Err(serde::de::Error::duplicate_field("commands"));
                            }
                            commands__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Overlap => {
                            if overlap__.is_some() {
                                return Err(serde::de::Error::duplicate_field("overlap"));
                            }
                            overlap__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Catchup => {
                            if catchup__.is_some() {
                                return Err(serde::de::Error::duplicate_field("catchup"));
                            }
                            catchup__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Retries => {
                            if retries__.is_some() {
                                return Err(serde::de::Error::duplicate_field("retries"));
                            }
                            retries__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Notify => {
                            if notify__.is_some() {
                                return Err(serde::de::Error::duplicate_field("notify"));
                            }
                            notify__ = Some(map_.next_value()?);
                        }
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CreatedBy => {
                            if created_by__.is_some() {
                                return Err(serde::de::Error::duplicate_field("createdBy"));
                            }
                            created_by__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ApprovedBy => {
                            if approved_by__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvedBy"));
                            }
                            approved_by__ = Some(map_.next_value()?);
                        }
                        GeneratedField::NextRunMs => {
                            if next_run_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nextRunMs"));
                            }
                            next_run_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::LastState => {
                            if last_state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("lastState"));
                            }
                            last_state__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LastRunMs => {
                            if last_run_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("lastRunMs"));
                            }
                            last_run_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Label => {
                            if label__.is_some() {
                                return Err(serde::de::Error::duplicate_field("label"));
                            }
                            label__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Runtime => {
                            if runtime__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runtime"));
                            }
                            runtime__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Recent => {
                            if recent__.is_some() {
                                return Err(serde::de::Error::duplicate_field("recent"));
                            }
                            recent__ = Some(map_.next_value()?);
                        }
                        GeneratedField::UpcomingMs => {
                            if upcoming_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("upcomingMs"));
                            }
                            upcoming_ms__ = 
                                Some(map_.next_value::<Vec<::pbjson::private::NumberDeserialize<_>>>()?
                                    .into_iter().map(|x| x.0).collect())
                            ;
                        }
                        GeneratedField::PausedMs => {
                            if paused_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pausedMs"));
                            }
                            paused_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(Schedule {
                    id: id__.unwrap_or_default(),
                    project: project__.unwrap_or_default(),
                    name: name__.unwrap_or_default(),
                    cron: cron__.unwrap_or_default(),
                    every: every__.unwrap_or_default(),
                    at_ms: at_ms__.unwrap_or_default(),
                    tz: tz__.unwrap_or_default(),
                    kind: kind__.unwrap_or_default(),
                    run: run__.unwrap_or_default(),
                    goal: goal__.unwrap_or_default(),
                    timeout_s: timeout_s__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                    machine: machine__.unwrap_or_default(),
                    secrets: secrets__.unwrap_or_default(),
                    egress: egress__.unwrap_or_default(),
                    commands: commands__.unwrap_or_default(),
                    overlap: overlap__.unwrap_or_default(),
                    catchup: catchup__.unwrap_or_default(),
                    retries: retries__.unwrap_or_default(),
                    notify: notify__.unwrap_or_default(),
                    state: state__.unwrap_or_default(),
                    created_by: created_by__.unwrap_or_default(),
                    approved_by: approved_by__.unwrap_or_default(),
                    next_run_ms: next_run_ms__.unwrap_or_default(),
                    last_state: last_state__.unwrap_or_default(),
                    last_run_ms: last_run_ms__.unwrap_or_default(),
                    label: label__.unwrap_or_default(),
                    runtime: runtime__.unwrap_or_default(),
                    recent: recent__.unwrap_or_default(),
                    upcoming_ms: upcoming_ms__.unwrap_or_default(),
                    paused_ms: paused_ms__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Schedule", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScheduleAct {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.action.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScheduleAct", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.action.is_empty() {
            struct_ser.serialize_field("action", &self.action)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScheduleAct {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "action",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Action,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "action" => Ok(GeneratedField::Action),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScheduleAct;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScheduleAct")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScheduleAct, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut action__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Action => {
                            if action__.is_some() {
                                return Err(serde::de::Error::duplicate_field("action"));
                            }
                            action__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScheduleAct {
                    id: id__.unwrap_or_default(),
                    action: action__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScheduleAct", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScheduleEvent {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.schedule.is_some() {
            len += 1;
        }
        if self.run.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScheduleEvent", len)?;
        if let Some(v) = self.schedule.as_ref() {
            struct_ser.serialize_field("schedule", v)?;
        }
        if let Some(v) = self.run.as_ref() {
            struct_ser.serialize_field("run", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScheduleEvent {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "schedule",
            "run",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Schedule,
            Run,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "schedule" => Ok(GeneratedField::Schedule),
                            "run" => Ok(GeneratedField::Run),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScheduleEvent;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScheduleEvent")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScheduleEvent, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut schedule__ = None;
                let mut run__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Schedule => {
                            if schedule__.is_some() {
                                return Err(serde::de::Error::duplicate_field("schedule"));
                            }
                            schedule__ = map_.next_value()?;
                        }
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ScheduleEvent {
                    schedule: schedule__,
                    run: run__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScheduleEvent", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScheduleHistory {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.runs.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScheduleHistory", len)?;
        if !self.runs.is_empty() {
            struct_ser.serialize_field("runs", &self.runs)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScheduleHistory {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "runs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Runs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "runs" => Ok(GeneratedField::Runs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScheduleHistory;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScheduleHistory")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScheduleHistory, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut runs__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Runs => {
                            if runs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runs"));
                            }
                            runs__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScheduleHistory {
                    runs: runs__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScheduleHistory", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScheduleList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.project.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScheduleList", len)?;
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScheduleList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "project",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Project,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "project" => Ok(GeneratedField::Project),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScheduleList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScheduleList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScheduleList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut project__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScheduleList {
                    project: project__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScheduleList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScheduleRun {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.schedule.is_empty() {
            len += 1;
        }
        if self.for_ms != 0 {
            len += 1;
        }
        if self.started_ms != 0 {
            len += 1;
        }
        if self.ended_ms != 0 {
            len += 1;
        }
        if !self.machine_name.is_empty() {
            len += 1;
        }
        if !self.state.is_empty() {
            len += 1;
        }
        if self.exit_code != 0 {
            len += 1;
        }
        if !self.log.is_empty() {
            len += 1;
        }
        if self.attempt != 0 {
            len += 1;
        }
        if !self.thread.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScheduleRun", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.schedule.is_empty() {
            struct_ser.serialize_field("schedule", &self.schedule)?;
        }
        if self.for_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("forMs", ToString::to_string(&self.for_ms).as_str())?;
        }
        if self.started_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("startedMs", ToString::to_string(&self.started_ms).as_str())?;
        }
        if self.ended_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("endedMs", ToString::to_string(&self.ended_ms).as_str())?;
        }
        if !self.machine_name.is_empty() {
            struct_ser.serialize_field("machineName", &self.machine_name)?;
        }
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        if self.exit_code != 0 {
            struct_ser.serialize_field("exitCode", &self.exit_code)?;
        }
        if !self.log.is_empty() {
            struct_ser.serialize_field("log", &self.log)?;
        }
        if self.attempt != 0 {
            struct_ser.serialize_field("attempt", &self.attempt)?;
        }
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScheduleRun {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "schedule",
            "for_ms",
            "forMs",
            "started_ms",
            "startedMs",
            "ended_ms",
            "endedMs",
            "machine_name",
            "machineName",
            "state",
            "exit_code",
            "exitCode",
            "log",
            "attempt",
            "thread",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Schedule,
            ForMs,
            StartedMs,
            EndedMs,
            MachineName,
            State,
            ExitCode,
            Log,
            Attempt,
            Thread,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "schedule" => Ok(GeneratedField::Schedule),
                            "forMs" | "for_ms" => Ok(GeneratedField::ForMs),
                            "startedMs" | "started_ms" => Ok(GeneratedField::StartedMs),
                            "endedMs" | "ended_ms" => Ok(GeneratedField::EndedMs),
                            "machineName" | "machine_name" => Ok(GeneratedField::MachineName),
                            "state" => Ok(GeneratedField::State),
                            "exitCode" | "exit_code" => Ok(GeneratedField::ExitCode),
                            "log" => Ok(GeneratedField::Log),
                            "attempt" => Ok(GeneratedField::Attempt),
                            "thread" => Ok(GeneratedField::Thread),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScheduleRun;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScheduleRun")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScheduleRun, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut schedule__ = None;
                let mut for_ms__ = None;
                let mut started_ms__ = None;
                let mut ended_ms__ = None;
                let mut machine_name__ = None;
                let mut state__ = None;
                let mut exit_code__ = None;
                let mut log__ = None;
                let mut attempt__ = None;
                let mut thread__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Schedule => {
                            if schedule__.is_some() {
                                return Err(serde::de::Error::duplicate_field("schedule"));
                            }
                            schedule__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ForMs => {
                            if for_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("forMs"));
                            }
                            for_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::StartedMs => {
                            if started_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("startedMs"));
                            }
                            started_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::EndedMs => {
                            if ended_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("endedMs"));
                            }
                            ended_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::MachineName => {
                            if machine_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("machineName"));
                            }
                            machine_name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExitCode => {
                            if exit_code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exitCode"));
                            }
                            exit_code__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Log => {
                            if log__.is_some() {
                                return Err(serde::de::Error::duplicate_field("log"));
                            }
                            log__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Attempt => {
                            if attempt__.is_some() {
                                return Err(serde::de::Error::duplicate_field("attempt"));
                            }
                            attempt__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScheduleRun {
                    id: id__.unwrap_or_default(),
                    schedule: schedule__.unwrap_or_default(),
                    for_ms: for_ms__.unwrap_or_default(),
                    started_ms: started_ms__.unwrap_or_default(),
                    ended_ms: ended_ms__.unwrap_or_default(),
                    machine_name: machine_name__.unwrap_or_default(),
                    state: state__.unwrap_or_default(),
                    exit_code: exit_code__.unwrap_or_default(),
                    log: log__.unwrap_or_default(),
                    attempt: attempt__.unwrap_or_default(),
                    thread: thread__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScheduleRun", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScheduleRuns {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScheduleRuns", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScheduleRuns {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScheduleRuns;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScheduleRuns")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScheduleRuns, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScheduleRuns {
                    id: id__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScheduleRuns", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScheduleSet {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.schedule.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScheduleSet", len)?;
        if let Some(v) = self.schedule.as_ref() {
            struct_ser.serialize_field("schedule", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScheduleSet {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "schedule",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Schedule,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "schedule" => Ok(GeneratedField::Schedule),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScheduleSet;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScheduleSet")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScheduleSet, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut schedule__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Schedule => {
                            if schedule__.is_some() {
                                return Err(serde::de::Error::duplicate_field("schedule"));
                            }
                            schedule__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ScheduleSet {
                    schedule: schedule__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScheduleSet", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Schedules {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.schedules.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Schedules", len)?;
        if !self.schedules.is_empty() {
            struct_ser.serialize_field("schedules", &self.schedules)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Schedules {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "schedules",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Schedules,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "schedules" => Ok(GeneratedField::Schedules),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Schedules;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Schedules")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Schedules, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut schedules__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Schedules => {
                            if schedules__.is_some() {
                                return Err(serde::de::Error::duplicate_field("schedules"));
                            }
                            schedules__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Schedules {
                    schedules: schedules__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Schedules", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScreenControl {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if self.take_over {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScreenControl", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if self.take_over {
            struct_ser.serialize_field("takeOver", &self.take_over)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScreenControl {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "take_over",
            "takeOver",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            TakeOver,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "takeOver" | "take_over" => Ok(GeneratedField::TakeOver),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScreenControl;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScreenControl")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScreenControl, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut take_over__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::TakeOver => {
                            if take_over__.is_some() {
                                return Err(serde::de::Error::duplicate_field("takeOver"));
                            }
                            take_over__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScreenControl {
                    run: run__.unwrap_or_default(),
                    take_over: take_over__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScreenControl", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScreenFrame {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.jpeg.is_empty() {
            len += 1;
        }
        if self.width != 0 {
            len += 1;
        }
        if self.height != 0 {
            len += 1;
        }
        if self.frame != 0 {
            len += 1;
        }
        if self.cover {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScreenFrame", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.jpeg.is_empty() {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("jpeg", pbjson::private::base64::encode(&self.jpeg).as_str())?;
        }
        if self.width != 0 {
            struct_ser.serialize_field("width", &self.width)?;
        }
        if self.height != 0 {
            struct_ser.serialize_field("height", &self.height)?;
        }
        if self.frame != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("frame", ToString::to_string(&self.frame).as_str())?;
        }
        if self.cover {
            struct_ser.serialize_field("cover", &self.cover)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScreenFrame {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "jpeg",
            "width",
            "height",
            "frame",
            "cover",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Jpeg,
            Width,
            Height,
            Frame,
            Cover,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "jpeg" => Ok(GeneratedField::Jpeg),
                            "width" => Ok(GeneratedField::Width),
                            "height" => Ok(GeneratedField::Height),
                            "frame" => Ok(GeneratedField::Frame),
                            "cover" => Ok(GeneratedField::Cover),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScreenFrame;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScreenFrame")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScreenFrame, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut jpeg__ = None;
                let mut width__ = None;
                let mut height__ = None;
                let mut frame__ = None;
                let mut cover__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Jpeg => {
                            if jpeg__.is_some() {
                                return Err(serde::de::Error::duplicate_field("jpeg"));
                            }
                            jpeg__ = 
                                Some(map_.next_value::<::pbjson::private::BytesDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Width => {
                            if width__.is_some() {
                                return Err(serde::de::Error::duplicate_field("width"));
                            }
                            width__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Height => {
                            if height__.is_some() {
                                return Err(serde::de::Error::duplicate_field("height"));
                            }
                            height__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Frame => {
                            if frame__.is_some() {
                                return Err(serde::de::Error::duplicate_field("frame"));
                            }
                            frame__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Cover => {
                            if cover__.is_some() {
                                return Err(serde::de::Error::duplicate_field("cover"));
                            }
                            cover__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScreenFrame {
                    run: run__.unwrap_or_default(),
                    jpeg: jpeg__.unwrap_or_default(),
                    width: width__.unwrap_or_default(),
                    height: height__.unwrap_or_default(),
                    frame: frame__.unwrap_or_default(),
                    cover: cover__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScreenFrame", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScreenInfo {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if self.live {
            len += 1;
        }
        if !self.driving.is_empty() {
            len += 1;
        }
        if self.width != 0 {
            len += 1;
        }
        if self.height != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScreenInfo", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if self.live {
            struct_ser.serialize_field("live", &self.live)?;
        }
        if !self.driving.is_empty() {
            struct_ser.serialize_field("driving", &self.driving)?;
        }
        if self.width != 0 {
            struct_ser.serialize_field("width", &self.width)?;
        }
        if self.height != 0 {
            struct_ser.serialize_field("height", &self.height)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScreenInfo {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "live",
            "driving",
            "width",
            "height",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Live,
            Driving,
            Width,
            Height,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "live" => Ok(GeneratedField::Live),
                            "driving" => Ok(GeneratedField::Driving),
                            "width" => Ok(GeneratedField::Width),
                            "height" => Ok(GeneratedField::Height),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScreenInfo;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScreenInfo")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScreenInfo, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut live__ = None;
                let mut driving__ = None;
                let mut width__ = None;
                let mut height__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Live => {
                            if live__.is_some() {
                                return Err(serde::de::Error::duplicate_field("live"));
                            }
                            live__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Driving => {
                            if driving__.is_some() {
                                return Err(serde::de::Error::duplicate_field("driving"));
                            }
                            driving__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Width => {
                            if width__.is_some() {
                                return Err(serde::de::Error::duplicate_field("width"));
                            }
                            width__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Height => {
                            if height__.is_some() {
                                return Err(serde::de::Error::duplicate_field("height"));
                            }
                            height__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(ScreenInfo {
                    run: run__.unwrap_or_default(),
                    live: live__.unwrap_or_default(),
                    driving: driving__.unwrap_or_default(),
                    width: width__.unwrap_or_default(),
                    height: height__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScreenInfo", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScreenInput {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if !self.action.is_empty() {
            len += 1;
        }
        if self.x != 0 {
            len += 1;
        }
        if self.y != 0 {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        if self.dy != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScreenInput", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if !self.action.is_empty() {
            struct_ser.serialize_field("action", &self.action)?;
        }
        if self.x != 0 {
            struct_ser.serialize_field("x", &self.x)?;
        }
        if self.y != 0 {
            struct_ser.serialize_field("y", &self.y)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if self.dy != 0 {
            struct_ser.serialize_field("dy", &self.dy)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScreenInput {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "action",
            "x",
            "y",
            "text",
            "dy",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Action,
            X,
            Y,
            Text,
            Dy,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "action" => Ok(GeneratedField::Action),
                            "x" => Ok(GeneratedField::X),
                            "y" => Ok(GeneratedField::Y),
                            "text" => Ok(GeneratedField::Text),
                            "dy" => Ok(GeneratedField::Dy),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScreenInput;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScreenInput")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScreenInput, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut action__ = None;
                let mut x__ = None;
                let mut y__ = None;
                let mut text__ = None;
                let mut dy__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Action => {
                            if action__.is_some() {
                                return Err(serde::de::Error::duplicate_field("action"));
                            }
                            action__ = Some(map_.next_value()?);
                        }
                        GeneratedField::X => {
                            if x__.is_some() {
                                return Err(serde::de::Error::duplicate_field("x"));
                            }
                            x__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Y => {
                            if y__.is_some() {
                                return Err(serde::de::Error::duplicate_field("y"));
                            }
                            y__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Dy => {
                            if dy__.is_some() {
                                return Err(serde::de::Error::duplicate_field("dy"));
                            }
                            dy__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(ScreenInput {
                    run: run__.unwrap_or_default(),
                    action: action__.unwrap_or_default(),
                    x: x__.unwrap_or_default(),
                    y: y__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                    dy: dy__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScreenInput", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScreenLive {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.url.is_empty() {
            len += 1;
        }
        if !self.token.is_empty() {
            len += 1;
        }
        if !self.room.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScreenLive", len)?;
        if !self.url.is_empty() {
            struct_ser.serialize_field("url", &self.url)?;
        }
        if !self.token.is_empty() {
            struct_ser.serialize_field("token", &self.token)?;
        }
        if !self.room.is_empty() {
            struct_ser.serialize_field("room", &self.room)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScreenLive {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "url",
            "token",
            "room",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Url,
            Token,
            Room,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "url" => Ok(GeneratedField::Url),
                            "token" => Ok(GeneratedField::Token),
                            "room" => Ok(GeneratedField::Room),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScreenLive;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScreenLive")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScreenLive, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut url__ = None;
                let mut token__ = None;
                let mut room__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Url => {
                            if url__.is_some() {
                                return Err(serde::de::Error::duplicate_field("url"));
                            }
                            url__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Token => {
                            if token__.is_some() {
                                return Err(serde::de::Error::duplicate_field("token"));
                            }
                            token__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Room => {
                            if room__.is_some() {
                                return Err(serde::de::Error::duplicate_field("room"));
                            }
                            room__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScreenLive {
                    url: url__.unwrap_or_default(),
                    token: token__.unwrap_or_default(),
                    room: room__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScreenLive", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ScreenWatch {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if self.on {
            len += 1;
        }
        if self.frames {
            len += 1;
        }
        if !self.livekit_url.is_empty() {
            len += 1;
        }
        if !self.livekit_token.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ScreenWatch", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if self.on {
            struct_ser.serialize_field("on", &self.on)?;
        }
        if self.frames {
            struct_ser.serialize_field("frames", &self.frames)?;
        }
        if !self.livekit_url.is_empty() {
            struct_ser.serialize_field("livekitUrl", &self.livekit_url)?;
        }
        if !self.livekit_token.is_empty() {
            struct_ser.serialize_field("livekitToken", &self.livekit_token)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ScreenWatch {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "on",
            "frames",
            "livekit_url",
            "livekitUrl",
            "livekit_token",
            "livekitToken",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            On,
            Frames,
            LivekitUrl,
            LivekitToken,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "on" => Ok(GeneratedField::On),
                            "frames" => Ok(GeneratedField::Frames),
                            "livekitUrl" | "livekit_url" => Ok(GeneratedField::LivekitUrl),
                            "livekitToken" | "livekit_token" => Ok(GeneratedField::LivekitToken),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ScreenWatch;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ScreenWatch")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ScreenWatch, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut on__ = None;
                let mut frames__ = None;
                let mut livekit_url__ = None;
                let mut livekit_token__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::On => {
                            if on__.is_some() {
                                return Err(serde::de::Error::duplicate_field("on"));
                            }
                            on__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Frames => {
                            if frames__.is_some() {
                                return Err(serde::de::Error::duplicate_field("frames"));
                            }
                            frames__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LivekitUrl => {
                            if livekit_url__.is_some() {
                                return Err(serde::de::Error::duplicate_field("livekitUrl"));
                            }
                            livekit_url__ = Some(map_.next_value()?);
                        }
                        GeneratedField::LivekitToken => {
                            if livekit_token__.is_some() {
                                return Err(serde::de::Error::duplicate_field("livekitToken"));
                            }
                            livekit_token__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ScreenWatch {
                    run: run__.unwrap_or_default(),
                    on: on__.unwrap_or_default(),
                    frames: frames__.unwrap_or_default(),
                    livekit_url: livekit_url__.unwrap_or_default(),
                    livekit_token: livekit_token__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ScreenWatch", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for SessionState {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.state.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.SessionState", len)?;
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for SessionState {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "state",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            State,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "state" => Ok(GeneratedField::State),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = SessionState;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.SessionState")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<SessionState, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut state__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(SessionState {
                    state: state__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.SessionState", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Settings {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.coordinator_hosts.is_empty() {
            len += 1;
        }
        if self.max_parallel_per_subscription != 0 {
            len += 1;
        }
        if self.daily_spend_cap_usd != 0. {
            len += 1;
        }
        if !self.time_zone.is_empty() {
            len += 1;
        }
        if !self.default_worker_model.is_empty() {
            len += 1;
        }
        if self.switch_on_limit {
            len += 1;
        }
        if self.switch_back_after_reset {
            len += 1;
        }
        if !self.brief_time.is_empty() {
            len += 1;
        }
        if !self.brief_topics.is_empty() {
            len += 1;
        }
        if !self.approve_prod_with.is_empty() {
            len += 1;
        }
        if self.approvals_on_phone {
            len += 1;
        }
        if !self.quiet_hours.is_empty() {
            len += 1;
        }
        if !self.env_defaults.is_empty() {
            len += 1;
        }
        if self.onboarded {
            len += 1;
        }
        if !self.env_inbound.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Settings", len)?;
        if !self.coordinator_hosts.is_empty() {
            struct_ser.serialize_field("coordinatorHosts", &self.coordinator_hosts)?;
        }
        if self.max_parallel_per_subscription != 0 {
            struct_ser.serialize_field("maxParallelPerSubscription", &self.max_parallel_per_subscription)?;
        }
        if self.daily_spend_cap_usd != 0. {
            struct_ser.serialize_field("dailySpendCapUsd", &self.daily_spend_cap_usd)?;
        }
        if !self.time_zone.is_empty() {
            struct_ser.serialize_field("timeZone", &self.time_zone)?;
        }
        if !self.default_worker_model.is_empty() {
            struct_ser.serialize_field("defaultWorkerModel", &self.default_worker_model)?;
        }
        if self.switch_on_limit {
            struct_ser.serialize_field("switchOnLimit", &self.switch_on_limit)?;
        }
        if self.switch_back_after_reset {
            struct_ser.serialize_field("switchBackAfterReset", &self.switch_back_after_reset)?;
        }
        if !self.brief_time.is_empty() {
            struct_ser.serialize_field("briefTime", &self.brief_time)?;
        }
        if !self.brief_topics.is_empty() {
            struct_ser.serialize_field("briefTopics", &self.brief_topics)?;
        }
        if !self.approve_prod_with.is_empty() {
            struct_ser.serialize_field("approveProdWith", &self.approve_prod_with)?;
        }
        if self.approvals_on_phone {
            struct_ser.serialize_field("approvalsOnPhone", &self.approvals_on_phone)?;
        }
        if !self.quiet_hours.is_empty() {
            struct_ser.serialize_field("quietHours", &self.quiet_hours)?;
        }
        if !self.env_defaults.is_empty() {
            struct_ser.serialize_field("envDefaults", &self.env_defaults)?;
        }
        if self.onboarded {
            struct_ser.serialize_field("onboarded", &self.onboarded)?;
        }
        if !self.env_inbound.is_empty() {
            struct_ser.serialize_field("envInbound", &self.env_inbound)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Settings {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "coordinator_hosts",
            "coordinatorHosts",
            "max_parallel_per_subscription",
            "maxParallelPerSubscription",
            "daily_spend_cap_usd",
            "dailySpendCapUsd",
            "time_zone",
            "timeZone",
            "default_worker_model",
            "defaultWorkerModel",
            "switch_on_limit",
            "switchOnLimit",
            "switch_back_after_reset",
            "switchBackAfterReset",
            "brief_time",
            "briefTime",
            "brief_topics",
            "briefTopics",
            "approve_prod_with",
            "approveProdWith",
            "approvals_on_phone",
            "approvalsOnPhone",
            "quiet_hours",
            "quietHours",
            "env_defaults",
            "envDefaults",
            "onboarded",
            "env_inbound",
            "envInbound",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            CoordinatorHosts,
            MaxParallelPerSubscription,
            DailySpendCapUsd,
            TimeZone,
            DefaultWorkerModel,
            SwitchOnLimit,
            SwitchBackAfterReset,
            BriefTime,
            BriefTopics,
            ApproveProdWith,
            ApprovalsOnPhone,
            QuietHours,
            EnvDefaults,
            Onboarded,
            EnvInbound,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "coordinatorHosts" | "coordinator_hosts" => Ok(GeneratedField::CoordinatorHosts),
                            "maxParallelPerSubscription" | "max_parallel_per_subscription" => Ok(GeneratedField::MaxParallelPerSubscription),
                            "dailySpendCapUsd" | "daily_spend_cap_usd" => Ok(GeneratedField::DailySpendCapUsd),
                            "timeZone" | "time_zone" => Ok(GeneratedField::TimeZone),
                            "defaultWorkerModel" | "default_worker_model" => Ok(GeneratedField::DefaultWorkerModel),
                            "switchOnLimit" | "switch_on_limit" => Ok(GeneratedField::SwitchOnLimit),
                            "switchBackAfterReset" | "switch_back_after_reset" => Ok(GeneratedField::SwitchBackAfterReset),
                            "briefTime" | "brief_time" => Ok(GeneratedField::BriefTime),
                            "briefTopics" | "brief_topics" => Ok(GeneratedField::BriefTopics),
                            "approveProdWith" | "approve_prod_with" => Ok(GeneratedField::ApproveProdWith),
                            "approvalsOnPhone" | "approvals_on_phone" => Ok(GeneratedField::ApprovalsOnPhone),
                            "quietHours" | "quiet_hours" => Ok(GeneratedField::QuietHours),
                            "envDefaults" | "env_defaults" => Ok(GeneratedField::EnvDefaults),
                            "onboarded" => Ok(GeneratedField::Onboarded),
                            "envInbound" | "env_inbound" => Ok(GeneratedField::EnvInbound),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Settings;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Settings")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Settings, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut coordinator_hosts__ = None;
                let mut max_parallel_per_subscription__ = None;
                let mut daily_spend_cap_usd__ = None;
                let mut time_zone__ = None;
                let mut default_worker_model__ = None;
                let mut switch_on_limit__ = None;
                let mut switch_back_after_reset__ = None;
                let mut brief_time__ = None;
                let mut brief_topics__ = None;
                let mut approve_prod_with__ = None;
                let mut approvals_on_phone__ = None;
                let mut quiet_hours__ = None;
                let mut env_defaults__ = None;
                let mut onboarded__ = None;
                let mut env_inbound__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::CoordinatorHosts => {
                            if coordinator_hosts__.is_some() {
                                return Err(serde::de::Error::duplicate_field("coordinatorHosts"));
                            }
                            coordinator_hosts__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MaxParallelPerSubscription => {
                            if max_parallel_per_subscription__.is_some() {
                                return Err(serde::de::Error::duplicate_field("maxParallelPerSubscription"));
                            }
                            max_parallel_per_subscription__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::DailySpendCapUsd => {
                            if daily_spend_cap_usd__.is_some() {
                                return Err(serde::de::Error::duplicate_field("dailySpendCapUsd"));
                            }
                            daily_spend_cap_usd__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::TimeZone => {
                            if time_zone__.is_some() {
                                return Err(serde::de::Error::duplicate_field("timeZone"));
                            }
                            time_zone__ = Some(map_.next_value()?);
                        }
                        GeneratedField::DefaultWorkerModel => {
                            if default_worker_model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("defaultWorkerModel"));
                            }
                            default_worker_model__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SwitchOnLimit => {
                            if switch_on_limit__.is_some() {
                                return Err(serde::de::Error::duplicate_field("switchOnLimit"));
                            }
                            switch_on_limit__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SwitchBackAfterReset => {
                            if switch_back_after_reset__.is_some() {
                                return Err(serde::de::Error::duplicate_field("switchBackAfterReset"));
                            }
                            switch_back_after_reset__ = Some(map_.next_value()?);
                        }
                        GeneratedField::BriefTime => {
                            if brief_time__.is_some() {
                                return Err(serde::de::Error::duplicate_field("briefTime"));
                            }
                            brief_time__ = Some(map_.next_value()?);
                        }
                        GeneratedField::BriefTopics => {
                            if brief_topics__.is_some() {
                                return Err(serde::de::Error::duplicate_field("briefTopics"));
                            }
                            brief_topics__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ApproveProdWith => {
                            if approve_prod_with__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approveProdWith"));
                            }
                            approve_prod_with__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ApprovalsOnPhone => {
                            if approvals_on_phone__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalsOnPhone"));
                            }
                            approvals_on_phone__ = Some(map_.next_value()?);
                        }
                        GeneratedField::QuietHours => {
                            if quiet_hours__.is_some() {
                                return Err(serde::de::Error::duplicate_field("quietHours"));
                            }
                            quiet_hours__ = Some(map_.next_value()?);
                        }
                        GeneratedField::EnvDefaults => {
                            if env_defaults__.is_some() {
                                return Err(serde::de::Error::duplicate_field("envDefaults"));
                            }
                            env_defaults__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                        GeneratedField::Onboarded => {
                            if onboarded__.is_some() {
                                return Err(serde::de::Error::duplicate_field("onboarded"));
                            }
                            onboarded__ = Some(map_.next_value()?);
                        }
                        GeneratedField::EnvInbound => {
                            if env_inbound__.is_some() {
                                return Err(serde::de::Error::duplicate_field("envInbound"));
                            }
                            env_inbound__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                    }
                }
                Ok(Settings {
                    coordinator_hosts: coordinator_hosts__.unwrap_or_default(),
                    max_parallel_per_subscription: max_parallel_per_subscription__.unwrap_or_default(),
                    daily_spend_cap_usd: daily_spend_cap_usd__.unwrap_or_default(),
                    time_zone: time_zone__.unwrap_or_default(),
                    default_worker_model: default_worker_model__.unwrap_or_default(),
                    switch_on_limit: switch_on_limit__.unwrap_or_default(),
                    switch_back_after_reset: switch_back_after_reset__.unwrap_or_default(),
                    brief_time: brief_time__.unwrap_or_default(),
                    brief_topics: brief_topics__.unwrap_or_default(),
                    approve_prod_with: approve_prod_with__.unwrap_or_default(),
                    approvals_on_phone: approvals_on_phone__.unwrap_or_default(),
                    quiet_hours: quiet_hours__.unwrap_or_default(),
                    env_defaults: env_defaults__.unwrap_or_default(),
                    onboarded: onboarded__.unwrap_or_default(),
                    env_inbound: env_inbound__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Settings", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for SettingsGet {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.SettingsGet", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for SettingsGet {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = SettingsGet;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.SettingsGet")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<SettingsGet, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(SettingsGet {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.SettingsGet", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for SetupCode {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.code.is_empty() {
            len += 1;
        }
        if !self.command.is_empty() {
            len += 1;
        }
        if self.expires_ms != 0 {
            len += 1;
        }
        if !self.windows_command.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.SetupCode", len)?;
        if !self.code.is_empty() {
            struct_ser.serialize_field("code", &self.code)?;
        }
        if !self.command.is_empty() {
            struct_ser.serialize_field("command", &self.command)?;
        }
        if self.expires_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("expiresMs", ToString::to_string(&self.expires_ms).as_str())?;
        }
        if !self.windows_command.is_empty() {
            struct_ser.serialize_field("windowsCommand", &self.windows_command)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for SetupCode {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "code",
            "command",
            "expires_ms",
            "expiresMs",
            "windows_command",
            "windowsCommand",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Code,
            Command,
            ExpiresMs,
            WindowsCommand,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "code" => Ok(GeneratedField::Code),
                            "command" => Ok(GeneratedField::Command),
                            "expiresMs" | "expires_ms" => Ok(GeneratedField::ExpiresMs),
                            "windowsCommand" | "windows_command" => Ok(GeneratedField::WindowsCommand),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = SetupCode;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.SetupCode")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<SetupCode, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut code__ = None;
                let mut command__ = None;
                let mut expires_ms__ = None;
                let mut windows_command__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Code => {
                            if code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("code"));
                            }
                            code__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Command => {
                            if command__.is_some() {
                                return Err(serde::de::Error::duplicate_field("command"));
                            }
                            command__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpiresMs => {
                            if expires_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expiresMs"));
                            }
                            expires_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::WindowsCommand => {
                            if windows_command__.is_some() {
                                return Err(serde::de::Error::duplicate_field("windowsCommand"));
                            }
                            windows_command__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(SetupCode {
                    code: code__.unwrap_or_default(),
                    command: command__.unwrap_or_default(),
                    expires_ms: expires_ms__.unwrap_or_default(),
                    windows_command: windows_command__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.SetupCode", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for SetupCodeCreate {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.role.is_empty() {
            len += 1;
        }
        if !self.env.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.SetupCodeCreate", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.role.is_empty() {
            struct_ser.serialize_field("role", &self.role)?;
        }
        if !self.env.is_empty() {
            struct_ser.serialize_field("env", &self.env)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for SetupCodeCreate {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "role",
            "env",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Role,
            Env,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "name" => Ok(GeneratedField::Name),
                            "role" => Ok(GeneratedField::Role),
                            "env" => Ok(GeneratedField::Env),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = SetupCodeCreate;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.SetupCodeCreate")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<SetupCodeCreate, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut role__ = None;
                let mut env__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Role => {
                            if role__.is_some() {
                                return Err(serde::de::Error::duplicate_field("role"));
                            }
                            role__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Env => {
                            if env__.is_some() {
                                return Err(serde::de::Error::duplicate_field("env"));
                            }
                            env__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(SetupCodeCreate {
                    name: name__.unwrap_or_default(),
                    role: role__.unwrap_or_default(),
                    env: env__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.SetupCodeCreate", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for StreamCursor {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.stream.is_empty() {
            len += 1;
        }
        if self.since_seq != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.StreamCursor", len)?;
        if !self.stream.is_empty() {
            struct_ser.serialize_field("stream", &self.stream)?;
        }
        if self.since_seq != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("sinceSeq", ToString::to_string(&self.since_seq).as_str())?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for StreamCursor {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "stream",
            "since_seq",
            "sinceSeq",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Stream,
            SinceSeq,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "stream" => Ok(GeneratedField::Stream),
                            "sinceSeq" | "since_seq" => Ok(GeneratedField::SinceSeq),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = StreamCursor;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.StreamCursor")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<StreamCursor, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut stream__ = None;
                let mut since_seq__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Stream => {
                            if stream__.is_some() {
                                return Err(serde::de::Error::duplicate_field("stream"));
                            }
                            stream__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SinceSeq => {
                            if since_seq__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sinceSeq"));
                            }
                            since_seq__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(StreamCursor {
                    stream: stream__.unwrap_or_default(),
                    since_seq: since_seq__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.StreamCursor", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for StreamEvent {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.stream.is_empty() {
            len += 1;
        }
        if self.seq != 0 {
            len += 1;
        }
        if !self.id.is_empty() {
            len += 1;
        }
        if self.ts_ms != 0 {
            len += 1;
        }
        if !self.turn.is_empty() {
            len += 1;
        }
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.visibility.is_empty() {
            len += 1;
        }
        if self.body.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.StreamEvent", len)?;
        if !self.stream.is_empty() {
            struct_ser.serialize_field("stream", &self.stream)?;
        }
        if self.seq != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("seq", ToString::to_string(&self.seq).as_str())?;
        }
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if self.ts_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("tsMs", ToString::to_string(&self.ts_ms).as_str())?;
        }
        if !self.turn.is_empty() {
            struct_ser.serialize_field("turn", &self.turn)?;
        }
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.visibility.is_empty() {
            struct_ser.serialize_field("visibility", &self.visibility)?;
        }
        if let Some(v) = self.body.as_ref() {
            match v {
                stream_event::Body::ChatMessage(v) => {
                    struct_ser.serialize_field("chatMessage", v)?;
                }
                stream_event::Body::ThreadStarted(v) => {
                    struct_ser.serialize_field("threadStarted", v)?;
                }
                stream_event::Body::ThreadState(v) => {
                    struct_ser.serialize_field("threadState", v)?;
                }
                stream_event::Body::RunPlaced(v) => {
                    struct_ser.serialize_field("runPlaced", v)?;
                }
                stream_event::Body::RunMoved(v) => {
                    struct_ser.serialize_field("runMoved", v)?;
                }
                stream_event::Body::Plan(v) => {
                    struct_ser.serialize_field("plan", v)?;
                }
                stream_event::Body::AgentMessage(v) => {
                    struct_ser.serialize_field("agentMessage", v)?;
                }
                stream_event::Body::Thought(v) => {
                    struct_ser.serialize_field("thought", v)?;
                }
                stream_event::Body::ToolCall(v) => {
                    struct_ser.serialize_field("toolCall", v)?;
                }
                stream_event::Body::TurnEnd(v) => {
                    struct_ser.serialize_field("turnEnd", v)?;
                }
                stream_event::Body::SessionState(v) => {
                    struct_ser.serialize_field("sessionState", v)?;
                }
                stream_event::Body::CuStep(v) => {
                    struct_ser.serialize_field("cuStep", v)?;
                }
                stream_event::Body::Screen(v) => {
                    struct_ser.serialize_field("screen", v)?;
                }
                stream_event::Body::ApprovalRequested(v) => {
                    struct_ser.serialize_field("approvalRequested", v)?;
                }
                stream_event::Body::ApprovalResolved(v) => {
                    struct_ser.serialize_field("approvalResolved", v)?;
                }
                stream_event::Body::Question(v) => {
                    struct_ser.serialize_field("question", v)?;
                }
                stream_event::Body::ThreadFinished(v) => {
                    struct_ser.serialize_field("threadFinished", v)?;
                }
                stream_event::Body::OutputAdded(v) => {
                    struct_ser.serialize_field("outputAdded", v)?;
                }
                stream_event::Body::SubthreadStarted(v) => {
                    struct_ser.serialize_field("subthreadStarted", v)?;
                }
                stream_event::Body::PeerMessage(v) => {
                    struct_ser.serialize_field("peerMessage", v)?;
                }
                stream_event::Body::BriefPosted(v) => {
                    struct_ser.serialize_field("briefPosted", v)?;
                }
                stream_event::Body::Computer(v) => {
                    struct_ser.serialize_field("computer", v)?;
                }
                stream_event::Body::Usage(v) => {
                    struct_ser.serialize_field("usage", v)?;
                }
                stream_event::Body::LoginRequired(v) => {
                    struct_ser.serialize_field("loginRequired", v)?;
                }
                stream_event::Body::HostChanged(v) => {
                    struct_ser.serialize_field("hostChanged", v)?;
                }
                stream_event::Body::ModelChanged(v) => {
                    struct_ser.serialize_field("modelChanged", v)?;
                }
                stream_event::Body::QuietLine(v) => {
                    struct_ser.serialize_field("quietLine", v)?;
                }
                stream_event::Body::Decision(v) => {
                    struct_ser.serialize_field("decision", v)?;
                }
                stream_event::Body::UserMessage(v) => {
                    struct_ser.serialize_field("userMessage", v)?;
                }
                stream_event::Body::ScheduleEvent(v) => {
                    struct_ser.serialize_field("scheduleEvent", v)?;
                }
                stream_event::Body::Other(v) => {
                    struct_ser.serialize_field("other", v)?;
                }
            }
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for StreamEvent {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "stream",
            "seq",
            "id",
            "ts_ms",
            "tsMs",
            "turn",
            "kind",
            "visibility",
            "chat_message",
            "chatMessage",
            "thread_started",
            "threadStarted",
            "thread_state",
            "threadState",
            "run_placed",
            "runPlaced",
            "run_moved",
            "runMoved",
            "plan",
            "agent_message",
            "agentMessage",
            "thought",
            "tool_call",
            "toolCall",
            "turn_end",
            "turnEnd",
            "session_state",
            "sessionState",
            "cu_step",
            "cuStep",
            "screen",
            "approval_requested",
            "approvalRequested",
            "approval_resolved",
            "approvalResolved",
            "question",
            "thread_finished",
            "threadFinished",
            "output_added",
            "outputAdded",
            "subthread_started",
            "subthreadStarted",
            "peer_message",
            "peerMessage",
            "brief_posted",
            "briefPosted",
            "computer",
            "usage",
            "login_required",
            "loginRequired",
            "host_changed",
            "hostChanged",
            "model_changed",
            "modelChanged",
            "quiet_line",
            "quietLine",
            "decision",
            "user_message",
            "userMessage",
            "schedule_event",
            "scheduleEvent",
            "other",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Stream,
            Seq,
            Id,
            TsMs,
            Turn,
            Kind,
            Visibility,
            ChatMessage,
            ThreadStarted,
            ThreadState,
            RunPlaced,
            RunMoved,
            Plan,
            AgentMessage,
            Thought,
            ToolCall,
            TurnEnd,
            SessionState,
            CuStep,
            Screen,
            ApprovalRequested,
            ApprovalResolved,
            Question,
            ThreadFinished,
            OutputAdded,
            SubthreadStarted,
            PeerMessage,
            BriefPosted,
            Computer,
            Usage,
            LoginRequired,
            HostChanged,
            ModelChanged,
            QuietLine,
            Decision,
            UserMessage,
            ScheduleEvent,
            Other,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "stream" => Ok(GeneratedField::Stream),
                            "seq" => Ok(GeneratedField::Seq),
                            "id" => Ok(GeneratedField::Id),
                            "tsMs" | "ts_ms" => Ok(GeneratedField::TsMs),
                            "turn" => Ok(GeneratedField::Turn),
                            "kind" => Ok(GeneratedField::Kind),
                            "visibility" => Ok(GeneratedField::Visibility),
                            "chatMessage" | "chat_message" => Ok(GeneratedField::ChatMessage),
                            "threadStarted" | "thread_started" => Ok(GeneratedField::ThreadStarted),
                            "threadState" | "thread_state" => Ok(GeneratedField::ThreadState),
                            "runPlaced" | "run_placed" => Ok(GeneratedField::RunPlaced),
                            "runMoved" | "run_moved" => Ok(GeneratedField::RunMoved),
                            "plan" => Ok(GeneratedField::Plan),
                            "agentMessage" | "agent_message" => Ok(GeneratedField::AgentMessage),
                            "thought" => Ok(GeneratedField::Thought),
                            "toolCall" | "tool_call" => Ok(GeneratedField::ToolCall),
                            "turnEnd" | "turn_end" => Ok(GeneratedField::TurnEnd),
                            "sessionState" | "session_state" => Ok(GeneratedField::SessionState),
                            "cuStep" | "cu_step" => Ok(GeneratedField::CuStep),
                            "screen" => Ok(GeneratedField::Screen),
                            "approvalRequested" | "approval_requested" => Ok(GeneratedField::ApprovalRequested),
                            "approvalResolved" | "approval_resolved" => Ok(GeneratedField::ApprovalResolved),
                            "question" => Ok(GeneratedField::Question),
                            "threadFinished" | "thread_finished" => Ok(GeneratedField::ThreadFinished),
                            "outputAdded" | "output_added" => Ok(GeneratedField::OutputAdded),
                            "subthreadStarted" | "subthread_started" => Ok(GeneratedField::SubthreadStarted),
                            "peerMessage" | "peer_message" => Ok(GeneratedField::PeerMessage),
                            "briefPosted" | "brief_posted" => Ok(GeneratedField::BriefPosted),
                            "computer" => Ok(GeneratedField::Computer),
                            "usage" => Ok(GeneratedField::Usage),
                            "loginRequired" | "login_required" => Ok(GeneratedField::LoginRequired),
                            "hostChanged" | "host_changed" => Ok(GeneratedField::HostChanged),
                            "modelChanged" | "model_changed" => Ok(GeneratedField::ModelChanged),
                            "quietLine" | "quiet_line" => Ok(GeneratedField::QuietLine),
                            "decision" => Ok(GeneratedField::Decision),
                            "userMessage" | "user_message" => Ok(GeneratedField::UserMessage),
                            "scheduleEvent" | "schedule_event" => Ok(GeneratedField::ScheduleEvent),
                            "other" => Ok(GeneratedField::Other),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = StreamEvent;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.StreamEvent")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<StreamEvent, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut stream__ = None;
                let mut seq__ = None;
                let mut id__ = None;
                let mut ts_ms__ = None;
                let mut turn__ = None;
                let mut kind__ = None;
                let mut visibility__ = None;
                let mut body__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Stream => {
                            if stream__.is_some() {
                                return Err(serde::de::Error::duplicate_field("stream"));
                            }
                            stream__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Seq => {
                            if seq__.is_some() {
                                return Err(serde::de::Error::duplicate_field("seq"));
                            }
                            seq__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::TsMs => {
                            if ts_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tsMs"));
                            }
                            ts_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Turn => {
                            if turn__.is_some() {
                                return Err(serde::de::Error::duplicate_field("turn"));
                            }
                            turn__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Visibility => {
                            if visibility__.is_some() {
                                return Err(serde::de::Error::duplicate_field("visibility"));
                            }
                            visibility__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ChatMessage => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("chatMessage"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ChatMessage)
;
                        }
                        GeneratedField::ThreadStarted => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadStarted"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ThreadStarted)
;
                        }
                        GeneratedField::ThreadState => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadState"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ThreadState)
;
                        }
                        GeneratedField::RunPlaced => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runPlaced"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::RunPlaced)
;
                        }
                        GeneratedField::RunMoved => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runMoved"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::RunMoved)
;
                        }
                        GeneratedField::Plan => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("plan"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Plan)
;
                        }
                        GeneratedField::AgentMessage => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("agentMessage"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::AgentMessage)
;
                        }
                        GeneratedField::Thought => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thought"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Thought)
;
                        }
                        GeneratedField::ToolCall => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("toolCall"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ToolCall)
;
                        }
                        GeneratedField::TurnEnd => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("turnEnd"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::TurnEnd)
;
                        }
                        GeneratedField::SessionState => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sessionState"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::SessionState)
;
                        }
                        GeneratedField::CuStep => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("cuStep"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::CuStep)
;
                        }
                        GeneratedField::Screen => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("screen"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Screen)
;
                        }
                        GeneratedField::ApprovalRequested => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalRequested"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ApprovalRequested)
;
                        }
                        GeneratedField::ApprovalResolved => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("approvalResolved"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ApprovalResolved)
;
                        }
                        GeneratedField::Question => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("question"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Question)
;
                        }
                        GeneratedField::ThreadFinished => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threadFinished"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ThreadFinished)
;
                        }
                        GeneratedField::OutputAdded => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputAdded"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::OutputAdded)
;
                        }
                        GeneratedField::SubthreadStarted => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("subthreadStarted"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::SubthreadStarted)
;
                        }
                        GeneratedField::PeerMessage => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("peerMessage"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::PeerMessage)
;
                        }
                        GeneratedField::BriefPosted => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("briefPosted"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::BriefPosted)
;
                        }
                        GeneratedField::Computer => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("computer"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Computer)
;
                        }
                        GeneratedField::Usage => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usage"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Usage)
;
                        }
                        GeneratedField::LoginRequired => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("loginRequired"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::LoginRequired)
;
                        }
                        GeneratedField::HostChanged => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("hostChanged"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::HostChanged)
;
                        }
                        GeneratedField::ModelChanged => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("modelChanged"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ModelChanged)
;
                        }
                        GeneratedField::QuietLine => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("quietLine"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::QuietLine)
;
                        }
                        GeneratedField::Decision => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("decision"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Decision)
;
                        }
                        GeneratedField::UserMessage => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("userMessage"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::UserMessage)
;
                        }
                        GeneratedField::ScheduleEvent => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scheduleEvent"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::ScheduleEvent)
;
                        }
                        GeneratedField::Other => {
                            if body__.is_some() {
                                return Err(serde::de::Error::duplicate_field("other"));
                            }
                            body__ = map_.next_value::<::std::option::Option<_>>()?.map(stream_event::Body::Other)
;
                        }
                    }
                }
                Ok(StreamEvent {
                    stream: stream__.unwrap_or_default(),
                    seq: seq__.unwrap_or_default(),
                    id: id__.unwrap_or_default(),
                    ts_ms: ts_ms__.unwrap_or_default(),
                    turn: turn__.unwrap_or_default(),
                    kind: kind__.unwrap_or_default(),
                    visibility: visibility__.unwrap_or_default(),
                    body: body__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.StreamEvent", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for StreamEvents {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.events.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.StreamEvents", len)?;
        if !self.events.is_empty() {
            struct_ser.serialize_field("events", &self.events)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for StreamEvents {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "events",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Events,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "events" => Ok(GeneratedField::Events),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = StreamEvents;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.StreamEvents")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<StreamEvents, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut events__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Events => {
                            if events__.is_some() {
                                return Err(serde::de::Error::duplicate_field("events"));
                            }
                            events__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(StreamEvents {
                    events: events__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.StreamEvents", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Subscribe {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.streams.is_empty() {
            len += 1;
        }
        if !self.detail.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Subscribe", len)?;
        if !self.streams.is_empty() {
            struct_ser.serialize_field("streams", &self.streams)?;
        }
        if !self.detail.is_empty() {
            struct_ser.serialize_field("detail", &self.detail)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Subscribe {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "streams",
            "detail",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Streams,
            Detail,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "streams" => Ok(GeneratedField::Streams),
                            "detail" => Ok(GeneratedField::Detail),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Subscribe;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Subscribe")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Subscribe, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut streams__ = None;
                let mut detail__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Streams => {
                            if streams__.is_some() {
                                return Err(serde::de::Error::duplicate_field("streams"));
                            }
                            streams__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Detail => {
                            if detail__.is_some() {
                                return Err(serde::de::Error::duplicate_field("detail"));
                            }
                            detail__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Subscribe {
                    streams: streams__.unwrap_or_default(),
                    detail: detail__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Subscribe", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for SubthreadStarted {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.thread.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.SubthreadStarted", len)?;
        if let Some(v) = self.thread.as_ref() {
            struct_ser.serialize_field("thread", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for SubthreadStarted {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = SubthreadStarted;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.SubthreadStarted")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<SubthreadStarted, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = map_.next_value()?;
                        }
                    }
                }
                Ok(SubthreadStarted {
                    thread: thread__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.SubthreadStarted", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Thought {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.text.is_empty() {
            len += 1;
        }
        if self.append {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Thought", len)?;
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if self.append {
            struct_ser.serialize_field("append", &self.append)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Thought {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "text",
            "append",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Text,
            Append,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "text" => Ok(GeneratedField::Text),
                            "append" => Ok(GeneratedField::Append),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Thought;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Thought")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Thought, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut text__ = None;
                let mut append__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Append => {
                            if append__.is_some() {
                                return Err(serde::de::Error::duplicate_field("append"));
                            }
                            append__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Thought {
                    text: text__.unwrap_or_default(),
                    append: append__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Thought", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Thread {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.project.is_empty() {
            len += 1;
        }
        if !self.parent.is_empty() {
            len += 1;
        }
        if !self.title.is_empty() {
            len += 1;
        }
        if !self.goal.is_empty() {
            len += 1;
        }
        if !self.state.is_empty() {
            len += 1;
        }
        if !self.reason.is_empty() {
            len += 1;
        }
        if !self.fix.is_empty() {
            len += 1;
        }
        if !self.latest.is_empty() {
            len += 1;
        }
        if self.needs.is_some() {
            len += 1;
        }
        if !self.harness.is_empty() {
            len += 1;
        }
        if !self.provider.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        if self.created_ms != 0 {
            len += 1;
        }
        if self.updated_ms != 0 {
            len += 1;
        }
        if !self.schedule_label.is_empty() {
            len += 1;
        }
        if !self.pause_reason.is_empty() {
            len += 1;
        }
        if !self.inbound.is_empty() {
            len += 1;
        }
        if self.active {
            len += 1;
        }
        if !self.sign_in.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Thread", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if !self.parent.is_empty() {
            struct_ser.serialize_field("parent", &self.parent)?;
        }
        if !self.title.is_empty() {
            struct_ser.serialize_field("title", &self.title)?;
        }
        if !self.goal.is_empty() {
            struct_ser.serialize_field("goal", &self.goal)?;
        }
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        if !self.reason.is_empty() {
            struct_ser.serialize_field("reason", &self.reason)?;
        }
        if !self.fix.is_empty() {
            struct_ser.serialize_field("fix", &self.fix)?;
        }
        if !self.latest.is_empty() {
            struct_ser.serialize_field("latest", &self.latest)?;
        }
        if let Some(v) = self.needs.as_ref() {
            struct_ser.serialize_field("needs", v)?;
        }
        if !self.harness.is_empty() {
            struct_ser.serialize_field("harness", &self.harness)?;
        }
        if !self.provider.is_empty() {
            struct_ser.serialize_field("provider", &self.provider)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        if self.created_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("createdMs", ToString::to_string(&self.created_ms).as_str())?;
        }
        if self.updated_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("updatedMs", ToString::to_string(&self.updated_ms).as_str())?;
        }
        if !self.schedule_label.is_empty() {
            struct_ser.serialize_field("scheduleLabel", &self.schedule_label)?;
        }
        if !self.pause_reason.is_empty() {
            struct_ser.serialize_field("pauseReason", &self.pause_reason)?;
        }
        if !self.inbound.is_empty() {
            struct_ser.serialize_field("inbound", &self.inbound)?;
        }
        if self.active {
            struct_ser.serialize_field("active", &self.active)?;
        }
        if !self.sign_in.is_empty() {
            struct_ser.serialize_field("signIn", &self.sign_in)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Thread {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "project",
            "parent",
            "title",
            "goal",
            "state",
            "reason",
            "fix",
            "latest",
            "needs",
            "harness",
            "provider",
            "model",
            "created_ms",
            "createdMs",
            "updated_ms",
            "updatedMs",
            "schedule_label",
            "scheduleLabel",
            "pause_reason",
            "pauseReason",
            "inbound",
            "active",
            "sign_in",
            "signIn",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Project,
            Parent,
            Title,
            Goal,
            State,
            Reason,
            Fix,
            Latest,
            Needs,
            Harness,
            Provider,
            Model,
            CreatedMs,
            UpdatedMs,
            ScheduleLabel,
            PauseReason,
            Inbound,
            Active,
            SignIn,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "project" => Ok(GeneratedField::Project),
                            "parent" => Ok(GeneratedField::Parent),
                            "title" => Ok(GeneratedField::Title),
                            "goal" => Ok(GeneratedField::Goal),
                            "state" => Ok(GeneratedField::State),
                            "reason" => Ok(GeneratedField::Reason),
                            "fix" => Ok(GeneratedField::Fix),
                            "latest" => Ok(GeneratedField::Latest),
                            "needs" => Ok(GeneratedField::Needs),
                            "harness" => Ok(GeneratedField::Harness),
                            "provider" => Ok(GeneratedField::Provider),
                            "model" => Ok(GeneratedField::Model),
                            "createdMs" | "created_ms" => Ok(GeneratedField::CreatedMs),
                            "updatedMs" | "updated_ms" => Ok(GeneratedField::UpdatedMs),
                            "scheduleLabel" | "schedule_label" => Ok(GeneratedField::ScheduleLabel),
                            "pauseReason" | "pause_reason" => Ok(GeneratedField::PauseReason),
                            "inbound" => Ok(GeneratedField::Inbound),
                            "active" => Ok(GeneratedField::Active),
                            "signIn" | "sign_in" => Ok(GeneratedField::SignIn),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Thread;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Thread")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Thread, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut project__ = None;
                let mut parent__ = None;
                let mut title__ = None;
                let mut goal__ = None;
                let mut state__ = None;
                let mut reason__ = None;
                let mut fix__ = None;
                let mut latest__ = None;
                let mut needs__ = None;
                let mut harness__ = None;
                let mut provider__ = None;
                let mut model__ = None;
                let mut created_ms__ = None;
                let mut updated_ms__ = None;
                let mut schedule_label__ = None;
                let mut pause_reason__ = None;
                let mut inbound__ = None;
                let mut active__ = None;
                let mut sign_in__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Parent => {
                            if parent__.is_some() {
                                return Err(serde::de::Error::duplicate_field("parent"));
                            }
                            parent__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Title => {
                            if title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("title"));
                            }
                            title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Goal => {
                            if goal__.is_some() {
                                return Err(serde::de::Error::duplicate_field("goal"));
                            }
                            goal__ = Some(map_.next_value()?);
                        }
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Reason => {
                            if reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reason"));
                            }
                            reason__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Fix => {
                            if fix__.is_some() {
                                return Err(serde::de::Error::duplicate_field("fix"));
                            }
                            fix__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Latest => {
                            if latest__.is_some() {
                                return Err(serde::de::Error::duplicate_field("latest"));
                            }
                            latest__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Needs => {
                            if needs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("needs"));
                            }
                            needs__ = map_.next_value()?;
                        }
                        GeneratedField::Harness => {
                            if harness__.is_some() {
                                return Err(serde::de::Error::duplicate_field("harness"));
                            }
                            harness__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Provider => {
                            if provider__.is_some() {
                                return Err(serde::de::Error::duplicate_field("provider"));
                            }
                            provider__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                        GeneratedField::CreatedMs => {
                            if created_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("createdMs"));
                            }
                            created_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::UpdatedMs => {
                            if updated_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("updatedMs"));
                            }
                            updated_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::ScheduleLabel => {
                            if schedule_label__.is_some() {
                                return Err(serde::de::Error::duplicate_field("scheduleLabel"));
                            }
                            schedule_label__ = Some(map_.next_value()?);
                        }
                        GeneratedField::PauseReason => {
                            if pause_reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pauseReason"));
                            }
                            pause_reason__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Inbound => {
                            if inbound__.is_some() {
                                return Err(serde::de::Error::duplicate_field("inbound"));
                            }
                            inbound__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Active => {
                            if active__.is_some() {
                                return Err(serde::de::Error::duplicate_field("active"));
                            }
                            active__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SignIn => {
                            if sign_in__.is_some() {
                                return Err(serde::de::Error::duplicate_field("signIn"));
                            }
                            sign_in__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Thread {
                    id: id__.unwrap_or_default(),
                    project: project__.unwrap_or_default(),
                    parent: parent__.unwrap_or_default(),
                    title: title__.unwrap_or_default(),
                    goal: goal__.unwrap_or_default(),
                    state: state__.unwrap_or_default(),
                    reason: reason__.unwrap_or_default(),
                    fix: fix__.unwrap_or_default(),
                    latest: latest__.unwrap_or_default(),
                    needs: needs__,
                    harness: harness__.unwrap_or_default(),
                    provider: provider__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                    created_ms: created_ms__.unwrap_or_default(),
                    updated_ms: updated_ms__.unwrap_or_default(),
                    schedule_label: schedule_label__.unwrap_or_default(),
                    pause_reason: pause_reason__.unwrap_or_default(),
                    inbound: inbound__.unwrap_or_default(),
                    active: active__.unwrap_or_default(),
                    sign_in: sign_in__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Thread", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadAct {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.action.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadAct", len)?;
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.action.is_empty() {
            struct_ser.serialize_field("action", &self.action)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadAct {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
            "action",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
            Action,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            "action" => Ok(GeneratedField::Action),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadAct;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadAct")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadAct, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                let mut action__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Action => {
                            if action__.is_some() {
                                return Err(serde::de::Error::duplicate_field("action"));
                            }
                            action__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadAct {
                    thread: thread__.unwrap_or_default(),
                    action: action__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadAct", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadDetail {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.thread.is_some() {
            len += 1;
        }
        if !self.runs.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadDetail", len)?;
        if let Some(v) = self.thread.as_ref() {
            struct_ser.serialize_field("thread", v)?;
        }
        if !self.runs.is_empty() {
            struct_ser.serialize_field("runs", &self.runs)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadDetail {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
            "runs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
            Runs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            "runs" => Ok(GeneratedField::Runs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadDetail;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadDetail")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadDetail, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                let mut runs__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = map_.next_value()?;
                        }
                        GeneratedField::Runs => {
                            if runs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("runs"));
                            }
                            runs__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadDetail {
                    thread: thread__,
                    runs: runs__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadDetail", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadFinished {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.thread.is_some() {
            len += 1;
        }
        if !self.summary.is_empty() {
            len += 1;
        }
        if !self.outputs.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadFinished", len)?;
        if let Some(v) = self.thread.as_ref() {
            struct_ser.serialize_field("thread", v)?;
        }
        if !self.summary.is_empty() {
            struct_ser.serialize_field("summary", &self.summary)?;
        }
        if !self.outputs.is_empty() {
            struct_ser.serialize_field("outputs", &self.outputs)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadFinished {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
            "summary",
            "outputs",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
            Summary,
            Outputs,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            "summary" => Ok(GeneratedField::Summary),
                            "outputs" => Ok(GeneratedField::Outputs),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadFinished;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadFinished")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadFinished, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                let mut summary__ = None;
                let mut outputs__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = map_.next_value()?;
                        }
                        GeneratedField::Summary => {
                            if summary__.is_some() {
                                return Err(serde::de::Error::duplicate_field("summary"));
                            }
                            summary__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Outputs => {
                            if outputs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputs"));
                            }
                            outputs__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadFinished {
                    thread: thread__,
                    summary: summary__.unwrap_or_default(),
                    outputs: outputs__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadFinished", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadGet {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.thread.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadGet", len)?;
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadGet {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadGet;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadGet")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadGet, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadGet {
                    thread: thread__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadGet", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.project.is_empty() {
            len += 1;
        }
        if !self.state.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadList", len)?;
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if !self.state.is_empty() {
            struct_ser.serialize_field("state", &self.state)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "project",
            "state",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Project,
            State,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "project" => Ok(GeneratedField::Project),
                            "state" => Ok(GeneratedField::State),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut project__ = None;
                let mut state__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::State => {
                            if state__.is_some() {
                                return Err(serde::de::Error::duplicate_field("state"));
                            }
                            state__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadList {
                    project: project__.unwrap_or_default(),
                    state: state__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadSend {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.text.is_empty() {
            len += 1;
        }
        if self.steer {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadSend", len)?;
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if self.steer {
            struct_ser.serialize_field("steer", &self.steer)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadSend {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
            "text",
            "steer",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
            Text,
            Steer,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            "text" => Ok(GeneratedField::Text),
                            "steer" => Ok(GeneratedField::Steer),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadSend;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadSend")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadSend, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                let mut text__ = None;
                let mut steer__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Steer => {
                            if steer__.is_some() {
                                return Err(serde::de::Error::duplicate_field("steer"));
                            }
                            steer__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadSend {
                    thread: thread__.unwrap_or_default(),
                    text: text__.unwrap_or_default(),
                    steer: steer__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadSend", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadSetInbound {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.inbound.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadSetInbound", len)?;
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.inbound.is_empty() {
            struct_ser.serialize_field("inbound", &self.inbound)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadSetInbound {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
            "inbound",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
            Inbound,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            "inbound" => Ok(GeneratedField::Inbound),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadSetInbound;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadSetInbound")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadSetInbound, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                let mut inbound__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Inbound => {
                            if inbound__.is_some() {
                                return Err(serde::de::Error::duplicate_field("inbound"));
                            }
                            inbound__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadSetInbound {
                    thread: thread__.unwrap_or_default(),
                    inbound: inbound__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadSetInbound", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadSetModel {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.thread.is_empty() {
            len += 1;
        }
        if !self.model.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadSetModel", len)?;
        if !self.thread.is_empty() {
            struct_ser.serialize_field("thread", &self.thread)?;
        }
        if !self.model.is_empty() {
            struct_ser.serialize_field("model", &self.model)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadSetModel {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
            "model",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
            Model,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            "model" => Ok(GeneratedField::Model),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadSetModel;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadSetModel")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadSetModel, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                let mut model__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Model => {
                            if model__.is_some() {
                                return Err(serde::de::Error::duplicate_field("model"));
                            }
                            model__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ThreadSetModel {
                    thread: thread__.unwrap_or_default(),
                    model: model__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadSetModel", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadStarted {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.thread.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadStarted", len)?;
        if let Some(v) = self.thread.as_ref() {
            struct_ser.serialize_field("thread", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadStarted {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadStarted;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadStarted")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadStarted, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ThreadStarted {
                    thread: thread__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadStarted", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ThreadState {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.thread.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ThreadState", len)?;
        if let Some(v) = self.thread.as_ref() {
            struct_ser.serialize_field("thread", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ThreadState {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "thread",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Thread,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "thread" => Ok(GeneratedField::Thread),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ThreadState;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ThreadState")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ThreadState, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut thread__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Thread => {
                            if thread__.is_some() {
                                return Err(serde::de::Error::duplicate_field("thread"));
                            }
                            thread__ = map_.next_value()?;
                        }
                    }
                }
                Ok(ThreadState {
                    thread: thread__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ThreadState", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Threads {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.threads.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Threads", len)?;
        if !self.threads.is_empty() {
            struct_ser.serialize_field("threads", &self.threads)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Threads {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "threads",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Threads,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "threads" => Ok(GeneratedField::Threads),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Threads;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Threads")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Threads, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut threads__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Threads => {
                            if threads__.is_some() {
                                return Err(serde::de::Error::duplicate_field("threads"));
                            }
                            threads__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Threads {
                    threads: threads__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Threads", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ToolCall {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.status.is_empty() {
            len += 1;
        }
        if self.tool.is_some() {
            len += 1;
        }
        if !self.content.is_empty() {
            len += 1;
        }
        if self.exit_code != 0 {
            len += 1;
        }
        if !self.output.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ToolCall", len)?;
        if !self.status.is_empty() {
            struct_ser.serialize_field("status", &self.status)?;
        }
        if let Some(v) = self.tool.as_ref() {
            struct_ser.serialize_field("tool", v)?;
        }
        if !self.content.is_empty() {
            struct_ser.serialize_field("content", &self.content)?;
        }
        if self.exit_code != 0 {
            struct_ser.serialize_field("exitCode", &self.exit_code)?;
        }
        if !self.output.is_empty() {
            struct_ser.serialize_field("output", &self.output)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ToolCall {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "status",
            "tool",
            "content",
            "exit_code",
            "exitCode",
            "output",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Status,
            Tool,
            Content,
            ExitCode,
            Output,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "status" => Ok(GeneratedField::Status),
                            "tool" => Ok(GeneratedField::Tool),
                            "content" => Ok(GeneratedField::Content),
                            "exitCode" | "exit_code" => Ok(GeneratedField::ExitCode),
                            "output" => Ok(GeneratedField::Output),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ToolCall;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ToolCall")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ToolCall, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut status__ = None;
                let mut tool__ = None;
                let mut content__ = None;
                let mut exit_code__ = None;
                let mut output__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Status => {
                            if status__.is_some() {
                                return Err(serde::de::Error::duplicate_field("status"));
                            }
                            status__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Tool => {
                            if tool__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tool"));
                            }
                            tool__ = map_.next_value()?;
                        }
                        GeneratedField::Content => {
                            if content__.is_some() {
                                return Err(serde::de::Error::duplicate_field("content"));
                            }
                            content__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExitCode => {
                            if exit_code__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exitCode"));
                            }
                            exit_code__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Output => {
                            if output__.is_some() {
                                return Err(serde::de::Error::duplicate_field("output"));
                            }
                            output__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ToolCall {
                    status: status__.unwrap_or_default(),
                    tool: tool__,
                    content: content__.unwrap_or_default(),
                    exit_code: exit_code__.unwrap_or_default(),
                    output: output__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ToolCall", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ToolInfo {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.category.is_empty() {
            len += 1;
        }
        if !self.title.is_empty() {
            len += 1;
        }
        if !self.native.is_empty() {
            len += 1;
        }
        if !self.input_json.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.ToolInfo", len)?;
        if !self.category.is_empty() {
            struct_ser.serialize_field("category", &self.category)?;
        }
        if !self.title.is_empty() {
            struct_ser.serialize_field("title", &self.title)?;
        }
        if !self.native.is_empty() {
            struct_ser.serialize_field("native", &self.native)?;
        }
        if !self.input_json.is_empty() {
            struct_ser.serialize_field("inputJson", &self.input_json)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ToolInfo {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "category",
            "title",
            "native",
            "input_json",
            "inputJson",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Category,
            Title,
            Native,
            InputJson,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "category" => Ok(GeneratedField::Category),
                            "title" => Ok(GeneratedField::Title),
                            "native" => Ok(GeneratedField::Native),
                            "inputJson" | "input_json" => Ok(GeneratedField::InputJson),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ToolInfo;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.ToolInfo")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ToolInfo, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut category__ = None;
                let mut title__ = None;
                let mut native__ = None;
                let mut input_json__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Category => {
                            if category__.is_some() {
                                return Err(serde::de::Error::duplicate_field("category"));
                            }
                            category__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Title => {
                            if title__.is_some() {
                                return Err(serde::de::Error::duplicate_field("title"));
                            }
                            title__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Native => {
                            if native__.is_some() {
                                return Err(serde::de::Error::duplicate_field("native"));
                            }
                            native__ = Some(map_.next_value()?);
                        }
                        GeneratedField::InputJson => {
                            if input_json__.is_some() {
                                return Err(serde::de::Error::duplicate_field("inputJson"));
                            }
                            input_json__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ToolInfo {
                    category: category__.unwrap_or_default(),
                    title: title__.unwrap_or_default(),
                    native: native__.unwrap_or_default(),
                    input_json: input_json__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.ToolInfo", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for TurnEnd {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.input_tokens != 0 {
            len += 1;
        }
        if self.output_tokens != 0 {
            len += 1;
        }
        if self.cost_usd != 0. {
            len += 1;
        }
        if self.duration_ms != 0 {
            len += 1;
        }
        if !self.reason.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.TurnEnd", len)?;
        if self.input_tokens != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("inputTokens", ToString::to_string(&self.input_tokens).as_str())?;
        }
        if self.output_tokens != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("outputTokens", ToString::to_string(&self.output_tokens).as_str())?;
        }
        if self.cost_usd != 0. {
            struct_ser.serialize_field("costUsd", &self.cost_usd)?;
        }
        if self.duration_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("durationMs", ToString::to_string(&self.duration_ms).as_str())?;
        }
        if !self.reason.is_empty() {
            struct_ser.serialize_field("reason", &self.reason)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for TurnEnd {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "input_tokens",
            "inputTokens",
            "output_tokens",
            "outputTokens",
            "cost_usd",
            "costUsd",
            "duration_ms",
            "durationMs",
            "reason",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            InputTokens,
            OutputTokens,
            CostUsd,
            DurationMs,
            Reason,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "inputTokens" | "input_tokens" => Ok(GeneratedField::InputTokens),
                            "outputTokens" | "output_tokens" => Ok(GeneratedField::OutputTokens),
                            "costUsd" | "cost_usd" => Ok(GeneratedField::CostUsd),
                            "durationMs" | "duration_ms" => Ok(GeneratedField::DurationMs),
                            "reason" => Ok(GeneratedField::Reason),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = TurnEnd;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.TurnEnd")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<TurnEnd, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut input_tokens__ = None;
                let mut output_tokens__ = None;
                let mut cost_usd__ = None;
                let mut duration_ms__ = None;
                let mut reason__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::InputTokens => {
                            if input_tokens__.is_some() {
                                return Err(serde::de::Error::duplicate_field("inputTokens"));
                            }
                            input_tokens__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::OutputTokens => {
                            if output_tokens__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outputTokens"));
                            }
                            output_tokens__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::CostUsd => {
                            if cost_usd__.is_some() {
                                return Err(serde::de::Error::duplicate_field("costUsd"));
                            }
                            cost_usd__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::DurationMs => {
                            if duration_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("durationMs"));
                            }
                            duration_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Reason => {
                            if reason__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reason"));
                            }
                            reason__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(TurnEnd {
                    input_tokens: input_tokens__.unwrap_or_default(),
                    output_tokens: output_tokens__.unwrap_or_default(),
                    cost_usd: cost_usd__.unwrap_or_default(),
                    duration_ms: duration_ms__.unwrap_or_default(),
                    reason: reason__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.TurnEnd", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Unsubscribe {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.streams.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Unsubscribe", len)?;
        if !self.streams.is_empty() {
            struct_ser.serialize_field("streams", &self.streams)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Unsubscribe {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "streams",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Streams,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "streams" => Ok(GeneratedField::Streams),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Unsubscribe;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Unsubscribe")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Unsubscribe, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut streams__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Streams => {
                            if streams__.is_some() {
                                return Err(serde::de::Error::duplicate_field("streams"));
                            }
                            streams__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Unsubscribe {
                    streams: streams__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Unsubscribe", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Usage {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.login.is_empty() {
            len += 1;
        }
        if !self.provider.is_empty() {
            len += 1;
        }
        if self.utilization != 0. {
            len += 1;
        }
        if !self.window.is_empty() {
            len += 1;
        }
        if self.resets_ms != 0 {
            len += 1;
        }
        if !self.status.is_empty() {
            len += 1;
        }
        if self.running != 0 {
            len += 1;
        }
        if self.max_parallel != 0 {
            len += 1;
        }
        if self.spend_today_usd != 0. {
            len += 1;
        }
        if self.spend_cap_usd != 0. {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Usage", len)?;
        if !self.login.is_empty() {
            struct_ser.serialize_field("login", &self.login)?;
        }
        if !self.provider.is_empty() {
            struct_ser.serialize_field("provider", &self.provider)?;
        }
        if self.utilization != 0. {
            struct_ser.serialize_field("utilization", &self.utilization)?;
        }
        if !self.window.is_empty() {
            struct_ser.serialize_field("window", &self.window)?;
        }
        if self.resets_ms != 0 {
            #[allow(clippy::needless_borrow)]
            #[allow(clippy::needless_borrows_for_generic_args)]
            struct_ser.serialize_field("resetsMs", ToString::to_string(&self.resets_ms).as_str())?;
        }
        if !self.status.is_empty() {
            struct_ser.serialize_field("status", &self.status)?;
        }
        if self.running != 0 {
            struct_ser.serialize_field("running", &self.running)?;
        }
        if self.max_parallel != 0 {
            struct_ser.serialize_field("maxParallel", &self.max_parallel)?;
        }
        if self.spend_today_usd != 0. {
            struct_ser.serialize_field("spendTodayUsd", &self.spend_today_usd)?;
        }
        if self.spend_cap_usd != 0. {
            struct_ser.serialize_field("spendCapUsd", &self.spend_cap_usd)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Usage {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "login",
            "provider",
            "utilization",
            "window",
            "resets_ms",
            "resetsMs",
            "status",
            "running",
            "max_parallel",
            "maxParallel",
            "spend_today_usd",
            "spendTodayUsd",
            "spend_cap_usd",
            "spendCapUsd",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Login,
            Provider,
            Utilization,
            Window,
            ResetsMs,
            Status,
            Running,
            MaxParallel,
            SpendTodayUsd,
            SpendCapUsd,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "login" => Ok(GeneratedField::Login),
                            "provider" => Ok(GeneratedField::Provider),
                            "utilization" => Ok(GeneratedField::Utilization),
                            "window" => Ok(GeneratedField::Window),
                            "resetsMs" | "resets_ms" => Ok(GeneratedField::ResetsMs),
                            "status" => Ok(GeneratedField::Status),
                            "running" => Ok(GeneratedField::Running),
                            "maxParallel" | "max_parallel" => Ok(GeneratedField::MaxParallel),
                            "spendTodayUsd" | "spend_today_usd" => Ok(GeneratedField::SpendTodayUsd),
                            "spendCapUsd" | "spend_cap_usd" => Ok(GeneratedField::SpendCapUsd),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Usage;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Usage")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Usage, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut login__ = None;
                let mut provider__ = None;
                let mut utilization__ = None;
                let mut window__ = None;
                let mut resets_ms__ = None;
                let mut status__ = None;
                let mut running__ = None;
                let mut max_parallel__ = None;
                let mut spend_today_usd__ = None;
                let mut spend_cap_usd__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Login => {
                            if login__.is_some() {
                                return Err(serde::de::Error::duplicate_field("login"));
                            }
                            login__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Provider => {
                            if provider__.is_some() {
                                return Err(serde::de::Error::duplicate_field("provider"));
                            }
                            provider__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Utilization => {
                            if utilization__.is_some() {
                                return Err(serde::de::Error::duplicate_field("utilization"));
                            }
                            utilization__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Window => {
                            if window__.is_some() {
                                return Err(serde::de::Error::duplicate_field("window"));
                            }
                            window__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ResetsMs => {
                            if resets_ms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("resetsMs"));
                            }
                            resets_ms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Status => {
                            if status__.is_some() {
                                return Err(serde::de::Error::duplicate_field("status"));
                            }
                            status__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Running => {
                            if running__.is_some() {
                                return Err(serde::de::Error::duplicate_field("running"));
                            }
                            running__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::MaxParallel => {
                            if max_parallel__.is_some() {
                                return Err(serde::de::Error::duplicate_field("maxParallel"));
                            }
                            max_parallel__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::SpendTodayUsd => {
                            if spend_today_usd__.is_some() {
                                return Err(serde::de::Error::duplicate_field("spendTodayUsd"));
                            }
                            spend_today_usd__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::SpendCapUsd => {
                            if spend_cap_usd__.is_some() {
                                return Err(serde::de::Error::duplicate_field("spendCapUsd"));
                            }
                            spend_cap_usd__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(Usage {
                    login: login__.unwrap_or_default(),
                    provider: provider__.unwrap_or_default(),
                    utilization: utilization__.unwrap_or_default(),
                    window: window__.unwrap_or_default(),
                    resets_ms: resets_ms__.unwrap_or_default(),
                    status: status__.unwrap_or_default(),
                    running: running__.unwrap_or_default(),
                    max_parallel: max_parallel__.unwrap_or_default(),
                    spend_today_usd: spend_today_usd__.unwrap_or_default(),
                    spend_cap_usd: spend_cap_usd__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Usage", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for UsageList {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let len = 0;
        let struct_ser = serializer.serialize_struct("protocol.v1.UsageList", len)?;
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for UsageList {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                            Err(serde::de::Error::unknown_field(value, FIELDS))
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = UsageList;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.UsageList")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<UsageList, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                while map_.next_key::<GeneratedField>()?.is_some() {
                    let _ = map_.next_value::<serde::de::IgnoredAny>()?;
                }
                Ok(UsageList {
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.UsageList", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for UsageReport {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.run.is_empty() {
            len += 1;
        }
        if self.usage.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.UsageReport", len)?;
        if !self.run.is_empty() {
            struct_ser.serialize_field("run", &self.run)?;
        }
        if let Some(v) = self.usage.as_ref() {
            struct_ser.serialize_field("usage", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for UsageReport {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "run",
            "usage",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Run,
            Usage,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "run" => Ok(GeneratedField::Run),
                            "usage" => Ok(GeneratedField::Usage),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = UsageReport;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.UsageReport")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<UsageReport, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut run__ = None;
                let mut usage__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Run => {
                            if run__.is_some() {
                                return Err(serde::de::Error::duplicate_field("run"));
                            }
                            run__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Usage => {
                            if usage__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usage"));
                            }
                            usage__ = map_.next_value()?;
                        }
                    }
                }
                Ok(UsageReport {
                    run: run__.unwrap_or_default(),
                    usage: usage__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.UsageReport", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for UsageUpdated {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.usage.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.UsageUpdated", len)?;
        if let Some(v) = self.usage.as_ref() {
            struct_ser.serialize_field("usage", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for UsageUpdated {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "usage",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Usage,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "usage" => Ok(GeneratedField::Usage),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = UsageUpdated;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.UsageUpdated")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<UsageUpdated, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut usage__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Usage => {
                            if usage__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usage"));
                            }
                            usage__ = map_.next_value()?;
                        }
                    }
                }
                Ok(UsageUpdated {
                    usage: usage__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.UsageUpdated", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Usages {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.usages.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Usages", len)?;
        if !self.usages.is_empty() {
            struct_ser.serialize_field("usages", &self.usages)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Usages {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "usages",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Usages,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "usages" => Ok(GeneratedField::Usages),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Usages;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Usages")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Usages, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut usages__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Usages => {
                            if usages__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usages"));
                            }
                            usages__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Usages {
                    usages: usages__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Usages", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for UserMessage {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.text.is_empty() {
            len += 1;
        }
        if !self.author_name.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.UserMessage", len)?;
        if !self.text.is_empty() {
            struct_ser.serialize_field("text", &self.text)?;
        }
        if !self.author_name.is_empty() {
            struct_ser.serialize_field("authorName", &self.author_name)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for UserMessage {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "text",
            "author_name",
            "authorName",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Text,
            AuthorName,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "text" => Ok(GeneratedField::Text),
                            "authorName" | "author_name" => Ok(GeneratedField::AuthorName),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = UserMessage;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.UserMessage")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<UserMessage, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut text__ = None;
                let mut author_name__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Text => {
                            if text__.is_some() {
                                return Err(serde::de::Error::duplicate_field("text"));
                            }
                            text__ = Some(map_.next_value()?);
                        }
                        GeneratedField::AuthorName => {
                            if author_name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("authorName"));
                            }
                            author_name__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(UserMessage {
                    text: text__.unwrap_or_default(),
                    author_name: author_name__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.UserMessage", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Wake {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.id.is_empty() {
            len += 1;
        }
        if !self.project.is_empty() {
            len += 1;
        }
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.envelope.is_empty() {
            len += 1;
        }
        if !self.context_pack.is_empty() {
            len += 1;
        }
        if !self.resume_session.is_empty() {
            len += 1;
        }
        if self.host.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.Wake", len)?;
        if !self.id.is_empty() {
            struct_ser.serialize_field("id", &self.id)?;
        }
        if !self.project.is_empty() {
            struct_ser.serialize_field("project", &self.project)?;
        }
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.envelope.is_empty() {
            struct_ser.serialize_field("envelope", &self.envelope)?;
        }
        if !self.context_pack.is_empty() {
            struct_ser.serialize_field("contextPack", &self.context_pack)?;
        }
        if !self.resume_session.is_empty() {
            struct_ser.serialize_field("resumeSession", &self.resume_session)?;
        }
        if let Some(v) = self.host.as_ref() {
            struct_ser.serialize_field("host", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Wake {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "id",
            "project",
            "kind",
            "envelope",
            "context_pack",
            "contextPack",
            "resume_session",
            "resumeSession",
            "host",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Id,
            Project,
            Kind,
            Envelope,
            ContextPack,
            ResumeSession,
            Host,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "id" => Ok(GeneratedField::Id),
                            "project" => Ok(GeneratedField::Project),
                            "kind" => Ok(GeneratedField::Kind),
                            "envelope" => Ok(GeneratedField::Envelope),
                            "contextPack" | "context_pack" => Ok(GeneratedField::ContextPack),
                            "resumeSession" | "resume_session" => Ok(GeneratedField::ResumeSession),
                            "host" => Ok(GeneratedField::Host),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Wake;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.Wake")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Wake, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut id__ = None;
                let mut project__ = None;
                let mut kind__ = None;
                let mut envelope__ = None;
                let mut context_pack__ = None;
                let mut resume_session__ = None;
                let mut host__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Id => {
                            if id__.is_some() {
                                return Err(serde::de::Error::duplicate_field("id"));
                            }
                            id__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Project => {
                            if project__.is_some() {
                                return Err(serde::de::Error::duplicate_field("project"));
                            }
                            project__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Envelope => {
                            if envelope__.is_some() {
                                return Err(serde::de::Error::duplicate_field("envelope"));
                            }
                            envelope__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ContextPack => {
                            if context_pack__.is_some() {
                                return Err(serde::de::Error::duplicate_field("contextPack"));
                            }
                            context_pack__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ResumeSession => {
                            if resume_session__.is_some() {
                                return Err(serde::de::Error::duplicate_field("resumeSession"));
                            }
                            resume_session__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Host => {
                            if host__.is_some() {
                                return Err(serde::de::Error::duplicate_field("host"));
                            }
                            host__ = map_.next_value()?;
                        }
                    }
                }
                Ok(Wake {
                    id: id__.unwrap_or_default(),
                    project: project__.unwrap_or_default(),
                    kind: kind__.unwrap_or_default(),
                    envelope: envelope__.unwrap_or_default(),
                    context_pack: context_pack__.unwrap_or_default(),
                    resume_session: resume_session__.unwrap_or_default(),
                    host: host__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.Wake", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for WakeDone {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.wake.is_empty() {
            len += 1;
        }
        if !self.host_session.is_empty() {
            len += 1;
        }
        if !self.outcome.is_empty() {
            len += 1;
        }
        if !self.error.is_empty() {
            len += 1;
        }
        if self.usage.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protocol.v1.WakeDone", len)?;
        if !self.wake.is_empty() {
            struct_ser.serialize_field("wake", &self.wake)?;
        }
        if !self.host_session.is_empty() {
            struct_ser.serialize_field("hostSession", &self.host_session)?;
        }
        if !self.outcome.is_empty() {
            struct_ser.serialize_field("outcome", &self.outcome)?;
        }
        if !self.error.is_empty() {
            struct_ser.serialize_field("error", &self.error)?;
        }
        if let Some(v) = self.usage.as_ref() {
            struct_ser.serialize_field("usage", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for WakeDone {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "wake",
            "host_session",
            "hostSession",
            "outcome",
            "error",
            "usage",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Wake,
            HostSession,
            Outcome,
            Error,
            Usage,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "wake" => Ok(GeneratedField::Wake),
                            "hostSession" | "host_session" => Ok(GeneratedField::HostSession),
                            "outcome" => Ok(GeneratedField::Outcome),
                            "error" => Ok(GeneratedField::Error),
                            "usage" => Ok(GeneratedField::Usage),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = WakeDone;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protocol.v1.WakeDone")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<WakeDone, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut wake__ = None;
                let mut host_session__ = None;
                let mut outcome__ = None;
                let mut error__ = None;
                let mut usage__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Wake => {
                            if wake__.is_some() {
                                return Err(serde::de::Error::duplicate_field("wake"));
                            }
                            wake__ = Some(map_.next_value()?);
                        }
                        GeneratedField::HostSession => {
                            if host_session__.is_some() {
                                return Err(serde::de::Error::duplicate_field("hostSession"));
                            }
                            host_session__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Outcome => {
                            if outcome__.is_some() {
                                return Err(serde::de::Error::duplicate_field("outcome"));
                            }
                            outcome__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Error => {
                            if error__.is_some() {
                                return Err(serde::de::Error::duplicate_field("error"));
                            }
                            error__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Usage => {
                            if usage__.is_some() {
                                return Err(serde::de::Error::duplicate_field("usage"));
                            }
                            usage__ = map_.next_value()?;
                        }
                    }
                }
                Ok(WakeDone {
                    wake: wake__.unwrap_or_default(),
                    host_session: host_session__.unwrap_or_default(),
                    outcome: outcome__.unwrap_or_default(),
                    error: error__.unwrap_or_default(),
                    usage: usage__,
                })
            }
        }
        deserializer.deserialize_struct("protocol.v1.WakeDone", FIELDS, GeneratedVisitor)
    }
}
