import ClientKit
import Foundation
import LocalAuthentication
import Security

/// This device's key for one broker: P-256, made in the Secure Enclave and never out of it; every signature takes
/// Face ID, Touch ID or the device passcode. The signed-in session enrolls it once, and signing the broker's challenge
/// with it confirms like a passkey (step-up). It needs no associated domain, so it works on a broker Apple cannot
/// reach, such as one on a private network, where the app's passkeys would open the broker's page in a browser sheet.
enum DeviceKey {
    private static func tag(_ host: String) -> Data { Data("\(AppInfo.scheme).device-key.\(host)".utf8) }

    #if targetEnvironment(simulator)
        // The simulator has no Secure Enclave, nobody to answer Face ID, and (unsigned, as the tests build it) no
        // keychain: its key is a plain P-256 key kept in the app's defaults. Never compiled into a device build.
        private static func load(_ host: String, context: LAContext? = nil) -> SecKey? {
            guard let raw = UserDefaults.standard.data(forKey: String(decoding: tag(host), as: UTF8.self)) else { return nil }
            let attrs: [String: Any] = [kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom, kSecAttrKeyClass as String: kSecAttrKeyClassPrivate]
            return SecKeyCreateWithData(raw as CFData, attrs as CFDictionary, nil)
        }

        private static func make(_ host: String) throws -> SecKey {
            let attrs: [String: Any] = [kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom, kSecAttrKeySizeInBits as String: 256]
            var err: Unmanaged<CFError>?
            guard let key = SecKeyCreateRandomKey(attrs as CFDictionary, &err), let raw = SecKeyCopyExternalRepresentation(key, &err) else {
                throw err?.takeRetainedValue() as Error? ?? BrokerError("No device key")
            }
            UserDefaults.standard.set(raw as Data, forKey: String(decoding: tag(host), as: UTF8.self))
            return key
        }
    #else
        private static func load(_ host: String, context: LAContext? = nil) -> SecKey? {
            var q: [String: Any] = [
                kSecClass as String: kSecClassKey, kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom,
                kSecAttrKeyClass as String: kSecAttrKeyClassPrivate, kSecAttrApplicationTag as String: tag(host),
                kSecUseDataProtectionKeychain as String: true, kSecReturnRef as String: true
            ]
            if let context { q[kSecUseAuthenticationContext as String] = context }
            var out: CFTypeRef?
            guard SecItemCopyMatching(q as CFDictionary, &out) == errSecSuccess, let out else { return nil }
            // A keychain query for a key class returns a SecKey; Core Foundation types have no conditional cast.
            // swiftlint:disable:next force_cast
            return (out as! SecKey)
        }

        private static func make(_ host: String) throws -> SecKey {
            var acErr: Unmanaged<CFError>?
            guard
                let ac = SecAccessControlCreateWithFlags(
                    nil, kSecAttrAccessibleWhenUnlockedThisDeviceOnly,
                    [.privateKeyUsage, .userPresence], &acErr)
            else {
                throw acErr?.takeRetainedValue() as Error? ?? BrokerError("No device key")
            }
            let attrs: [String: Any] = [
                kSecAttrKeyType as String: kSecAttrKeyTypeECSECPrimeRandom, kSecAttrKeySizeInBits as String: 256,
                kSecAttrTokenID as String: kSecAttrTokenIDSecureEnclave, kSecUseDataProtectionKeychain as String: true,
                kSecPrivateKeyAttrs as String: [
                    kSecAttrIsPermanent as String: true, kSecAttrApplicationTag as String: tag(host),
                    kSecAttrAccessControl as String: ac
                ] as [String: Any]
            ]
            var err: Unmanaged<CFError>?
            guard let key = SecKeyCreateRandomKey(attrs as CFDictionary, &err) else {
                throw err?.takeRetainedValue() as Error? ?? BrokerError("No device key")
            }
            return key
        }
    #endif

    /// The public half (X9.63, base64url), making the key the first time. Never prompts.
    private static func publicKey(_ host: String) throws -> String {
        let key = try load(host) ?? make(host)
        var err: Unmanaged<CFError>?
        guard let pub = SecKeyCopyPublicKey(key), let raw = SecKeyCopyExternalRepresentation(pub, &err) else {
            throw err?.takeRetainedValue() as Error? ?? BrokerError("No device key")
        }
        return (raw as Data).base64url
    }

    /// Signs with the key (ECDSA, SHA-256, DER). Blocks while the system asks for Face ID: call it off the main thread.
    private static func sign(_ message: Data, host: String, reason: String) throws -> Data {
        let context = LAContext()
        context.localizedReason = reason
        guard let key = load(host, context: context) else { throw BrokerError("No device key") }
        var err: Unmanaged<CFError>?
        guard let sig = SecKeyCreateSignature(key, .ecdsaSignatureMessageX962SHA256, message as CFData, &err) else {
            throw err?.takeRetainedValue() as Error? ?? BrokerError("No device key")
        }
        return sig as Data
    }

    private static func canceled(_ error: Error) -> Bool {
        let e = error as NSError
        let la: [LAError.Code] = [.userCancel, .appCancel, .systemCancel]
        return (e.domain == LAError.errorDomain && la.contains { $0.rawValue == e.code }) || e.code == Int(errSecUserCanceled)
    }

    /// Gives this session the device's key, making the key first if it has none. Quiet: nothing is asked. False when
    /// this device cannot hold one, or the session already holds another key; other failures throw.
    @MainActor
    @discardableResult
    static func enroll(model: AppModel) async throws -> Bool {
        guard let auth = model.auth, let host = model.broker?.host() else { return false }
        let pub: String
        do {
            pub = try await Task.detached { try publicKey(host) }.value
        } catch {
            // The simulator can always hold its key: a failure there is a bug, so it is shown, not worked around.
            #if targetEnvironment(simulator)
                throw BrokerError("Device key: \(error.localizedDescription)")
            #else
                return false
            #endif
        }
        do {
            try await auth.post("/v1/auth/device/enroll", ["publicKey": pub])
        } catch let e as BrokerError where e.code == "http_409" {
            return false
        }
        return true
    }

    /// Confirms with the device key (Face ID). False when this device cannot hold a key or the session holds another,
    /// so the caller uses a passkey; any other failure throws and is shown.
    @MainActor
    static func confirm(model: AppModel) async throws -> Bool {
        guard let auth = model.auth, let host = model.broker?.host(), try await enroll(model: model) else { return false }
        let begin = try await auth.post("/v1/auth/device/begin")
        guard let o = try JSONSerialization.jsonObject(with: begin) as? [String: Any], let challenge = o["challenge"] as? String else {
            throw BrokerError("start again")
        }
        let message = Data("app-stepup-v1\n\(o["rpId"] as? String ?? host)\n\(challenge)".utf8)
        let sig: Data
        do {
            sig = try await Task.detached { try sign(message, host: host, reason: "Confirm it\u{2019}s you") }.value
        } catch  where canceled(error) {
            throw BrokerError("Canceled")
        }
        try await auth.post("/v1/auth/device/finish", ["signature": sig.base64url])
        return true
    }
}
