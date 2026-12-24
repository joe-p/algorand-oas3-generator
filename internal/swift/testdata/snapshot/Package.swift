// swift-tools-version: 6.0

import PackageDescription

let package = Package(
    name: "Algorand",
    platforms: [
        .macOS(.v13),
        .iOS(.v16),
        .tvOS(.v16),
        .watchOS(.v9),
    ],
    products: [
        .library(name: "AlgorandProtocol", targets: ["AlgorandProtocol"]),
        .library(name: "AlgorandHTTP", targets: ["AlgorandHTTP"]),
        .library(name: "AlgorandAlgod", targets: ["AlgorandAlgod"]),
        .library(name: "AlgorandIndexer", targets: ["AlgorandIndexer"]),
    ],
    targets: [
        .target(name: "AlgorandProtocol"),
        .target(name: "AlgorandHTTP", dependencies: ["AlgorandProtocol"]),
        .target(name: "AlgorandAlgod", dependencies: ["AlgorandProtocol", "AlgorandHTTP"]),
        .target(name: "AlgorandIndexer", dependencies: ["AlgorandProtocol", "AlgorandHTTP"]),
    ]
)
