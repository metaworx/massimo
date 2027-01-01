// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

import MassimoKit
import MassimoShell
import UIKit

/// MassimoApp is the app's entry: one scene with the shell's one web view.
/// Everything else is in the local package (Package.swift).
@main
final class MassimoApp: UIResponder, UIApplicationDelegate {
    func application(_ application: UIApplication, configurationForConnecting session: UISceneSession, options: UIScene.ConnectionOptions) -> UISceneConfiguration {
        let configuration = UISceneConfiguration(name: nil, sessionRole: session.role)
        configuration.delegateClass = SceneDelegate.self
        return configuration
    }
}

final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession, options: UIScene.ConnectionOptions) {
        guard let windows = scene as? UIWindowScene else { return }
        // app/version.json's version, which the build writes (tools/app-ios/version.sh)
        let version = Bundle.main.object(forInfoDictionaryKey: "MassimoVersion") as? String ?? ""
        #if DEBUG
        let shell = DebugHook.shell(version: version)
        #else
        let shell = ShellViewController(store: NoServers(), version: version)
        #endif
        let window = UIWindow(windowScene: windows)
        window.rootViewController = shell
        window.makeKeyAndVisible()
        self.window = window
    }
}
