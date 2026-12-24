// These tests run against the crates generated from the specs in sources/; see TestRustBuild in
// rust_test.go.

use std::future::Future;
use std::sync::{Arc, Mutex};
use std::task::{Context, Poll, Waker};

// algorand_algod re-exports the protocol and HTTP crates, and the items of theirs that its API
// uses; the rest of the runtime is under the crates' own paths.
use algorand_algod::algorand_http::path_component;
use algorand_algod::algorand_protocol::WireContext;
use algorand_algod::*;

fn decode_json(data: &[u8]) -> Result<WireValue, WireError> {
    WireValue::decode(data, WireFormat::Json)
}

fn decode_msgpack(data: &[u8]) -> Result<WireValue, WireError> {
    WireValue::decode(data, WireFormat::Msgpack)
}

/// Standard base64, as `Bytes` encodes it in JSON.
fn base64_encode(data: &[u8]) -> String {
    let ctx = WireContext::new(WireFormat::Json);
    match Bytes::from(data).to_wire(ctx) {
        WireValue::String(s) => s,
        v => panic!("Bytes encoded as {v:?}"),
    }
}

/// Decodes base64, as `Bytes` decodes it from JSON.
fn base64_decode(s: &str) -> Option<Vec<u8>> {
    let ctx = WireContext::new(WireFormat::Json);
    Bytes::from_wire(&WireValue::String(s.into()), ctx)
        .ok()
        .map(Vec::from)
}

/// Runs a future that the stub transport completes without waiting.
fn block_on<F: Future>(f: F) -> F::Output {
    let mut f = std::pin::pin!(f);
    let mut cx = Context::from_waker(Waker::noop());
    loop {
        if let Poll::Ready(v) = f.as_mut().poll(&mut cx) {
            return v;
        }
    }
}

fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{:02x}", b)).collect()
}

fn address(byte: u8) -> Address {
    Address([byte; 32])
}

mod runtime {
    use super::*;

    #[test]
    fn sha512_256_abc() {
        assert_eq!(
            hex(&Sha512_256Digest::hash(b"abc").0),
            "53048e2681941ef99b2e29b76b4c7dabe4c2d0c634fc6d46e0e2f13107e7af23"
        );
    }

    #[test]
    fn zero_address() {
        let zero = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKQ";
        assert_eq!(Address::ZERO.to_string(), zero);
        assert_eq!(zero.parse::<Address>().unwrap(), Address::ZERO);
        assert!("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKA"
            .parse::<Address>()
            .is_err());
    }

    #[test]
    fn base64() {
        for data in [&b""[..], b"f", b"fo", b"foo", b"foob", b"fooba", b"foobar"] {
            assert_eq!(base64_decode(&base64_encode(data)).unwrap(), data);
        }
        assert_eq!(base64_encode(b"foobar"), "Zm9vYmFy");
        assert_eq!(base64_encode(b"fo"), "Zm8=");
        assert!(base64_decode("Zm9v!").is_none());
    }

    #[test]
    fn json_keeps_large_integers() {
        let v = decode_json(
            r#"{"a": 18446744073709551615, "b": -9223372036854775808, "c": 1.5, "d": "é😀😀"}"#
                .as_bytes(),
        )
        .unwrap();
        assert_eq!(v.get("a"), Some(&WireValue::Uint(u64::MAX)));
        assert_eq!(v.get("b"), Some(&WireValue::Int(i64::MIN)));
        assert_eq!(v.get("c"), Some(&WireValue::Float(1.5)));
        assert_eq!(v.get("d"), Some(&WireValue::String("é😀😀".into())));
        assert_eq!(decode_json(&v.encode(WireFormat::Json)).unwrap(), v);
        // Integers decode from floats only when exact and in range.
        let ctx = WireContext::new(WireFormat::Json);
        assert_eq!(u64::from_wire(&WireValue::Float(3.0), ctx), Ok(3));
        assert!(u64::from_wire(&WireValue::Float(18446744073709551616.0), ctx).is_err());
        assert!(u8::from_wire(&WireValue::Uint(256), ctx).is_err());
    }

    #[test]
    fn msgpack_round_trip() {
        let v = WireValue::Map(vec![
            (
                WireValue::String("b".into()),
                WireValue::Array(vec![
                    WireValue::Uint(0),
                    WireValue::Uint(200),
                    WireValue::Uint(70000),
                    WireValue::Uint(u64::MAX),
                    WireValue::Int(-1),
                    WireValue::Int(-200),
                    WireValue::Int(i64::MIN),
                ]),
            ),
            (
                WireValue::String("a".into()),
                WireValue::Bytes(vec![1, 2, 3]),
            ),
            (
                WireValue::Uint(7),
                WireValue::BinaryString(vec![0xff, 0xfe]),
            ),
            (WireValue::String("c".into()), WireValue::Null),
            (WireValue::String("d".into()), WireValue::Float(2.5)),
            (WireValue::String("e".into()), WireValue::Bool(true)),
        ]);
        let WireValue::Map(entries) = decode_msgpack(&v.encode(WireFormat::Msgpack)).unwrap()
        else {
            panic!("not a map");
        };
        // Canonical order: integer keys, then strings by their bytes.
        let keys: Vec<_> = entries.iter().map(|(k, _)| k.clone()).collect();
        let s = |k: &str| WireValue::String(k.into());
        assert_eq!(
            keys,
            vec![WireValue::Uint(7), s("a"), s("b"), s("c"), s("d"), s("e")]
        );
        let WireValue::Map(mut original) = v else {
            unreachable!()
        };
        let mut decoded = entries;
        original.sort();
        decoded.sort();
        assert_eq!(decoded, original);
    }
}

mod canonical_models {
    use super::*;

    #[test]
    fn zero_fields_are_omitted() {
        let count = AlgoCount {
            money: 5,
            reward_units: 0,
        };
        let mut expected = vec![0x81, 0xa3];
        expected.extend_from_slice(b"mon");
        expected.push(0x05);
        assert_eq!(count.encode(WireFormat::Msgpack), expected);
        assert_eq!(count.encode(WireFormat::Json), br#"{"mon":5}"#);
    }

    #[test]
    fn payment_encoding() {
        let txn = Transaction {
            header: TransactionHeader {
                fee: 1000,
                first_valid: 1,
                last_valid: 2,
                sender: address(1),
                ..Default::default()
            },
            fields: TransactionFields::Payment(PaymentTxnFields {
                amount: 5,
                receiver: address(2),
                ..Default::default()
            }),
        };
        let mut expected = vec![0x87];
        let mut key = |s: &str, value: &[u8]| {
            expected.push(0xa0 | s.len() as u8);
            expected.extend_from_slice(s.as_bytes());
            expected.extend_from_slice(value);
        };
        key("amt", &[0x05]);
        key("fee", &[0xcd, 0x03, 0xe8]);
        key("fv", &[0x01]);
        key("lv", &[0x02]);
        key("rcv", &[[0xc4, 32].as_slice(), &[2; 32]].concat());
        key("snd", &[[0xc4, 32].as_slice(), &[1; 32]].concat());
        key("type", &[[0xa3].as_slice(), b"pay"].concat());
        assert_eq!(txn.encode(WireFormat::Msgpack), expected);

        let stxn = SignedTransaction {
            signature: Some(Signature::Sig(Bytes(vec![9; 64]))),
            transaction: txn,
            ..Default::default()
        };
        assert_eq!(
            SignedTransaction::decode(&stxn.encode(WireFormat::Msgpack), WireFormat::Msgpack)
                .unwrap(),
            stxn
        );
        // In JSON, addresses are strings and byte arrays are base64.
        let json = decode_json(&stxn.encode(WireFormat::Json)).unwrap();
        assert_eq!(
            json.get("txn").and_then(|t| t.get("snd")),
            Some(&WireValue::String(address(1).to_string()))
        );
        assert_eq!(
            json.get("sig"),
            Some(&WireValue::String(base64_encode(&[9; 64])))
        );
        assert_eq!(
            SignedTransaction::decode(&stxn.encode(WireFormat::Json), WireFormat::Json).unwrap(),
            stxn
        );
    }

    #[test]
    fn embedded_structs_encode_flattened() {
        let txn = Transaction {
            header: TransactionHeader {
                sender: address(1),
                ..Default::default()
            },
            fields: TransactionFields::Payment(PaymentTxnFields {
                amount: 5,
                receiver: address(2),
                ..Default::default()
            }),
        };
        let in_block = SignedTransactionInBlock {
            signed_transaction_with_apply_data: SignedTransactionWithApplyData {
                signed_transaction: SignedTransaction {
                    signature: Some(Signature::Sig(Bytes(vec![9; 64]))),
                    transaction: txn,
                    ..Default::default()
                },
                apply_data: ApplyData {
                    sender_rewards: 3,
                    ..Default::default()
                },
            },
            has_genesis_id: true,
            ..Default::default()
        };
        // The embedded structs' fields share the outer map, in canonical key order.
        let WireValue::Map(entries) =
            decode_msgpack(&in_block.encode(WireFormat::Msgpack)).unwrap()
        else {
            panic!("not a map");
        };
        let keys: Vec<_> = entries.iter().map(|(k, _)| k.clone()).collect();
        let s = |k: &str| WireValue::String(k.into());
        assert_eq!(keys, vec![s("hgi"), s("rs"), s("sig"), s("txn")]);
        for format in [WireFormat::Msgpack, WireFormat::Json] {
            assert_eq!(
                SignedTransactionInBlock::decode(&in_block.encode(format), format).unwrap(),
                in_block
            );
        }
        assert!(SignedTransactionInBlock::default().is_wire_zero());
        assert_eq!(
            SignedTransactionInBlock::default().encode(WireFormat::Msgpack),
            vec![0x80]
        );
    }

    #[test]
    fn signed_transaction_has_at_most_one_signature() {
        let txn = Transaction {
            header: TransactionHeader {
                sender: address(1),
                ..Default::default()
            },
            fields: TransactionFields::Payment(PaymentTxnFields::default()),
        };
        let msig = MultisigSignature {
            version: 1,
            threshold: 1,
            ..Default::default()
        };
        let stxn = SignedTransaction {
            signature: Some(Signature::Msig(msig)),
            transaction: txn,
            ..Default::default()
        };
        assert_eq!(stxn.signature.as_ref().unwrap().sig_type(), SigType::Msig);
        let WireValue::Map(mut entries) =
            decode_msgpack(&stxn.encode(WireFormat::Msgpack)).unwrap()
        else {
            panic!("not a map");
        };
        let keys: Vec<_> = entries.iter().map(|(k, _)| k.clone()).collect();
        assert_eq!(
            keys,
            vec![
                WireValue::String("msig".into()),
                WireValue::String("txn".into())
            ]
        );
        for format in [WireFormat::Msgpack, WireFormat::Json] {
            assert_eq!(
                SignedTransaction::decode(&stxn.encode(format), format).unwrap(),
                stxn
            );
        }

        // A second signature makes the transaction invalid, so it fails to decode.
        entries.push((
            WireValue::String("sig".into()),
            WireValue::Bytes(vec![9; 64]),
        ));
        let err = SignedTransaction::decode(
            &WireValue::Map(entries).encode(WireFormat::Msgpack),
            WireFormat::Msgpack,
        )
        .unwrap_err();
        assert_eq!(
            err.path(),
            ["SignedTransaction".to_owned(), "msig".to_owned()]
        );

        // A signature field holding its zero value is no signature, as Algorand's canonical
        // encoding omits zero values. A state proof transaction has none.
        let unsigned =
            SignedTransaction::decode(br#"{"sig":"","txn":{"type":"stpf"}}"#, WireFormat::Json)
                .unwrap();
        assert_eq!(unsigned.signature, None);
        assert_eq!(
            unsigned.encode(WireFormat::Json),
            br#"{"txn":{"type":"stpf"}}"#.to_vec()
        );
    }

    #[test]
    fn access_entries_reference_at_most_one_resource() {
        // An empty entry is valid: it adds box quota.
        let holding = Resource::Holding(HoldingRef {
            address: 1,
            asset: 2,
        });
        assert_eq!(holding.resource_ref_type(), ResourceRefType::Holding);
        let access = vec![
            ResourceRef {
                resource: Some(Resource::Address(address(3))),
            },
            ResourceRef {
                resource: Some(Resource::Asset(7)),
            },
            ResourceRef {
                resource: Some(holding),
            },
            ResourceRef::default(),
        ];
        let txn = Transaction {
            fields: TransactionFields::ApplicationCall(ApplicationCallTxnFields {
                access,
                ..Default::default()
            }),
            ..Default::default()
        };
        for format in [WireFormat::Msgpack, WireFormat::Json] {
            assert_eq!(
                Transaction::decode(&txn.encode(format), format).unwrap(),
                txn
            );
        }
        let json = decode_json(&txn.encode(WireFormat::Json)).unwrap();
        let Some(WireValue::Array(entries)) = json.get("al") else {
            panic!("no access list");
        };
        assert_eq!(
            entries[1],
            WireValue::Map(vec![(WireValue::String("s".into()), WireValue::integer(7))])
        );

        let err = ResourceRef::decode(br#"{"p":1,"s":2}"#, WireFormat::Json).unwrap_err();
        assert_eq!(err.path(), ["ResourceRef".to_owned(), "p".to_owned()]);
    }

    #[test]
    fn logic_signatures_have_at_most_one_delegation() {
        // Without a delegation, the program is a contract account.
        let contract = LogicSignature {
            logic: Bytes(vec![1, 32, 1, 1, 34]),
            ..Default::default()
        };
        let msig = MultisigSignature {
            version: 1,
            threshold: 1,
            ..Default::default()
        };
        let delegated = LogicSignature {
            delegation: Some(Delegation::Lmsig(msig)),
            ..contract.clone()
        };
        assert_eq!(
            delegated
                .delegation
                .as_ref()
                .unwrap()
                .logic_sig_delegation_type(),
            LogicSigDelegationType::Lmsig
        );
        for lsig in [&contract, &delegated] {
            for format in [WireFormat::Msgpack, WireFormat::Json] {
                assert_eq!(
                    &LogicSignature::decode(&lsig.encode(format), format).unwrap(),
                    lsig
                );
            }
        }
        let WireValue::Map(entries) =
            decode_msgpack(&delegated.encode(WireFormat::Msgpack)).unwrap()
        else {
            panic!("not a map");
        };
        let keys: Vec<_> = entries.iter().map(|(k, _)| k.clone()).collect();
        assert_eq!(
            keys,
            vec![
                WireValue::String("l".into()),
                WireValue::String("lmsig".into())
            ]
        );

        let err = LogicSignature::decode(
            br#"{"l":"AQ==","sig":"CQ==","pqsig":{"slt":1}}"#,
            WireFormat::Json,
        )
        .unwrap_err();
        assert_eq!(
            err.path(),
            ["LogicSignature".to_owned(), "pqsig".to_owned()]
        );
    }

    #[test]
    fn value_deltas_are_tagged_by_action() {
        for (delta, json) in [
            (
                ValueDelta::SetBytes(ByteString::from("v")),
                r#"{"at":1,"bs":"v"}"#,
            ),
            (ValueDelta::SetUint(7), r#"{"at":2,"ui":7}"#),
            // A zero uint is omitted, but the action keeps the case.
            (ValueDelta::SetUint(0), r#"{"at":2}"#),
            (ValueDelta::Delete, r#"{"at":3}"#),
        ] {
            assert_eq!(delta.encode(WireFormat::Json), json.as_bytes().to_vec());
            assert_eq!(
                ValueDelta::decode(json.as_bytes(), WireFormat::Json).unwrap(),
                delta
            );
            assert_eq!(
                ValueDelta::decode(&delta.encode(WireFormat::Msgpack), WireFormat::Msgpack)
                    .unwrap(),
                delta
            );
            assert!(!delta.is_wire_zero());
        }
        assert_eq!(ValueDelta::Delete.delta_action(), DeltaAction::Delete);

        // Enums are Rust enums: a listed value is its variant, and any other is Unknown.
        assert_eq!(
            "pay".parse::<TransactionType>(),
            Ok(TransactionType::Payment)
        );
        assert_eq!(
            TransactionType::from(String::from("pay")),
            TransactionType::Payment
        );
        let future = TransactionType::from("future");
        assert!(matches!(&future, TransactionType::Unknown(v) if v.get() == "future"));
        assert_eq!(future.as_str(), "future");
        // UnknownValue refuses a listed value, so Unknown cannot hold one.
        assert_eq!(
            UnknownValue::<TransactionType>::new("pay".into()),
            Err(TransactionType::Payment)
        );
        let unknown = UnknownValue::<TransactionType>::new("future".into()).unwrap();
        assert_eq!(TransactionType::Unknown(unknown), future);
        assert_eq!(
            UnknownValue::<OnCompletion>::new(5),
            Err(OnCompletion::DeleteApplication)
        );
        assert_eq!(TransactionType::default().as_str(), "");
        assert_eq!(TransactionType::Payment.as_str(), "pay");
        assert_eq!(TransactionType::default().as_str(), "");
        assert_eq!(OnCompletion::from(5), OnCompletion::DeleteApplication);
        assert_eq!(u64::from(OnCompletion::DeleteApplication), 5);
        assert_eq!(
            (OnCompletion::OptIn.value(), OnCompletion::default()),
            (1, OnCompletion::NoOp)
        );
        assert_eq!(DeltaAction::default(), DeltaAction::from(0));
        assert!(matches!(DeltaAction::default(), DeltaAction::Unknown(v) if *v.get() == 0));

        // An action not listed here keeps its other entries as they are, including unknown ones.
        let future =
            ValueDelta::decode(br#"{"at":9,"bs":"x","new":[1]}"#, WireFormat::Json).unwrap();
        let ValueDelta::Unknown { action, raw } = &future else {
            panic!("not Unknown: {:?}", future);
        };
        assert_eq!(*action, DeltaAction::from(9));
        assert_eq!(raw.get("bs"), Some(&WireValue::String("x".into())));
        assert_eq!(
            future.encode(WireFormat::Json),
            br#"{"at":9,"bs":"x","new":[1]}"#.to_vec()
        );
        assert!(ValueDelta::default().is_wire_zero());
        assert_eq!(
            ValueDelta::decode(b"{}", WireFormat::Json).unwrap(),
            ValueDelta::default()
        );

        // A listed action with a field it does not use is invalid.
        let err = ValueDelta::decode(br#"{"at":3,"ui":1}"#, WireFormat::Json).unwrap_err();
        assert_eq!(err.path(), ["ValueDelta".to_owned(), "ui".to_owned()]);
    }

    #[test]
    fn transaction_fields_are_tagged_by_type() {
        // Each type's fields are encoded flattened, beside the header and the type.
        let txn = Transaction {
            header: TransactionHeader {
                fee: 1000,
                sender: address(1),
                ..Default::default()
            },
            fields: TransactionFields::AssetTransfer(AssetTransferTxnFields {
                asset_amount: 3,
                xfer_asset: 9,
                ..Default::default()
            }),
        };
        let WireValue::Map(entries) = decode_msgpack(&txn.encode(WireFormat::Msgpack)).unwrap()
        else {
            panic!("not a map");
        };
        let keys: Vec<_> = entries.iter().map(|(k, _)| k.clone()).collect();
        let s = |k: &str| WireValue::String(k.into());
        assert_eq!(
            keys,
            vec![s("aamt"), s("fee"), s("snd"), s("type"), s("xaid")]
        );
        for format in [WireFormat::Msgpack, WireFormat::Json] {
            assert_eq!(
                Transaction::decode(&txn.encode(format), format).unwrap(),
                txn
            );
        }
        assert_eq!(
            txn.fields.transaction_type(),
            TransactionType::AssetTransfer
        );

        // A heartbeat's fields are nested under hb.
        let hb = Transaction {
            fields: TransactionFields::Heartbeat(HeartbeatTxnFields {
                address: address(4),
                ..Default::default()
            }),
            ..Default::default()
        };
        let json = decode_json(&hb.encode(WireFormat::Json)).unwrap();
        assert_eq!(
            json.get("hb").and_then(|h| h.get("a")),
            Some(&WireValue::String(address(4).to_string()))
        );
        assert_eq!(
            Transaction::decode(&hb.encode(WireFormat::Json), WireFormat::Json).unwrap(),
            hb
        );

        // A node rejects a transaction with fields of another type, so it fails to decode.
        let err = Transaction::decode(br#"{"type":"pay","amt":1,"votefst":5}"#, WireFormat::Json)
            .unwrap_err();
        assert_eq!(err.path(), ["Transaction".to_owned()]);
        assert!(
            err.message().contains("KeyregTxnFields"),
            "{}",
            err.message()
        );
        let err = Transaction::decode(br#"{"type":"pay","hb":{"sd":"AQ=="}}"#, WireFormat::Json)
            .unwrap_err();
        assert_eq!(err.path(), ["Transaction".to_owned(), "hb".to_owned()]);

        // A type not listed keeps the entries outside the header as they are, including fields
        // that a later type adds, so that it encodes to the same bytes.
        let future = WireValue::Map(vec![
            (s("amt"), WireValue::Uint(1)),
            (s("fee"), WireValue::Uint(1000)),
            (s("newfld"), WireValue::Bytes(vec![7; 3])),
            (s("snd"), WireValue::Bytes(vec![1; 32])),
            (s("type"), WireValue::String("future".into())),
        ])
        .encode(WireFormat::Msgpack);
        let decoded = Transaction::decode(&future, WireFormat::Msgpack).unwrap();
        assert_eq!(decoded.header.fee, 1000);
        assert_eq!(decoded.header.sender, address(1));
        let TransactionFields::Unknown { txn_type, raw } = &decoded.fields else {
            panic!("not Unknown: {:?}", decoded.fields);
        };
        assert_eq!(txn_type.as_str(), "future");
        assert_eq!(
            raw,
            &WireValue::Map(vec![
                (s("amt"), WireValue::Uint(1)),
                (s("newfld"), WireValue::Bytes(vec![7; 3]))
            ])
        );
        assert_eq!(decoded.encode(WireFormat::Msgpack), future);
        assert!(Transaction::default().is_wire_zero());
    }

    #[test]
    fn absent_fields_decode_as_zero() {
        let txn = Transaction::decode(br#"{"type":"pay"}"#, WireFormat::Json).unwrap();
        assert_eq!(
            txn.fields,
            TransactionFields::Payment(PaymentTxnFields::default())
        );
        assert_eq!(txn.header.sender, Address::ZERO);
        assert_eq!(txn.fields.transaction_type(), TransactionType::Payment);
        let future = Transaction::decode(br#"{"type":"future"}"#, WireFormat::Json).unwrap();
        assert_eq!(future.fields.transaction_type().as_str(), "future");
    }

    #[test]
    fn raw_bytes_and_map_keys() {
        // {"ld": {3: {"\xff": {"at": 1, "bs": "\xfe"}}}, "lg": ["\xfd"]} with Go strings as msgpack str.
        let delta = WireValue::Map(vec![
            (
                WireValue::String("ld".into()),
                WireValue::Map(vec![(
                    WireValue::Uint(3),
                    WireValue::Map(vec![(
                        WireValue::BinaryString(vec![0xff]),
                        WireValue::Map(vec![
                            (WireValue::String("at".into()), WireValue::Uint(1)),
                            (
                                WireValue::String("bs".into()),
                                WireValue::BinaryString(vec![0xfe]),
                            ),
                        ]),
                    )]),
                )]),
            ),
            (
                WireValue::String("lg".into()),
                WireValue::Array(vec![WireValue::BinaryString(vec![0xfd])]),
            ),
        ]);
        let data = delta.encode(WireFormat::Msgpack);
        let decoded = TxnEvalDelta::decode(&data, WireFormat::Msgpack).unwrap();
        let value = &decoded.local_deltas[&3][&ByteString(vec![0xff])];
        assert_eq!(value, &ValueDelta::SetBytes(ByteString(vec![0xfe])));
        assert_eq!(decoded.logs, vec![ByteString(vec![0xfd])]);
        assert_eq!(decoded.encode(WireFormat::Msgpack), data);

        // JSON has decimal-string integer keys, and plain strings.
        let from_json = TxnEvalDelta::decode(
            br#"{"ld":{"3":{"k":{"at":2,"ui":7}}},"lg":["hi"]}"#,
            WireFormat::Json,
        )
        .unwrap();
        assert_eq!(
            from_json.local_deltas[&3][&ByteString::from("k")],
            ValueDelta::SetUint(7)
        );
        assert_eq!(from_json.logs, vec![ByteString::from("hi")]);
    }
}

// The expected values in these tests were computed by go-algorand, from the same transactions
// and block. Transaction IDs and block hashes are the SHA-512/256 of a prefix and the canonical
// msgpack encoding, so matching them shows that the encoding is byte-exact. Computing such
// identifiers is left to the SDK; the tests hash the encodings themselves.
mod canonical_vectors {
    use super::*;

    /// The SHA-512/256 of `prefix` followed by `data`, as go-algorand's crypto.HashObj computes it.
    fn hash(prefix: &str, data: &[u8]) -> Sha512_256Digest {
        Sha512_256Digest::hash(&[prefix.as_bytes(), data].concat())
    }

    fn transaction_id(transaction: &Transaction) -> String {
        hash("TX", &transaction.encode(WireFormat::Msgpack)).to_string()
    }

    /// A digest whose bytes count up from `first`.
    fn digest(first: u8) -> Sha512_256Digest {
        Sha512_256Digest(std::array::from_fn(|i| first + i as u8))
    }

    fn payment() -> Transaction {
        Transaction {
            header: TransactionHeader {
                fee: 1000,
                first_valid: 100,
                genesis_id: "testnet-v1.0".into(),
                genesis_hash: digest(7),
                last_valid: 1100,
                note: Bytes(b"hello".to_vec()),
                sender: address(1),
                ..Default::default()
            },
            fields: TransactionFields::Payment(PaymentTxnFields {
                amount: 5000,
                receiver: address(2),
                ..Default::default()
            }),
        }
    }

    fn app_call() -> Transaction {
        Transaction {
            header: TransactionHeader {
                fee: 2000,
                first_valid: 100,
                genesis_hash: digest(7),
                last_valid: 1100,
                sender: address(3),
                ..Default::default()
            },
            fields: TransactionFields::ApplicationCall(ApplicationCallTxnFields {
                application_args: vec![Bytes(b"arg".to_vec())],
                application_id: 1234,
                ..Default::default()
            }),
        }
    }

    #[test]
    fn digest_forms() {
        let id: Sha512_256Digest = "XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA"
            .parse()
            .unwrap();
        assert_eq!(
            id.to_string(),
            "XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA"
        );
        assert_eq!(
            Sha512_256Digest::decode(&id.encode(WireFormat::Msgpack), WireFormat::Msgpack).unwrap(),
            id
        );
        assert_eq!(
            decode_json(&id.encode(WireFormat::Json)).unwrap(),
            WireValue::String(base64_encode(&id.0))
        );
        assert!("XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZL"
            .parse::<Sha512_256Digest>()
            .is_err());
        assert!(Sha512_256Digest::try_from(&[0u8; 31][..]).is_err());
        // A transaction without a group omits it, and decodes it as None.
        let decoded =
            Transaction::decode(&payment().encode(WireFormat::Msgpack), WireFormat::Msgpack)
                .unwrap();
        assert_eq!(decoded.header.group, None);
    }

    #[test]
    fn zero_is_none() {
        // Some holding the zero value encodes as None does, and decodes as None.
        let mut txn = payment();
        let plain = txn.encode(WireFormat::Msgpack);
        txn.header.group = Some(Sha512_256Digest::ZERO);
        txn.header.rekey_to = Some(Address::ZERO);
        txn.header.lease = Some([0; 32]);
        assert_eq!(txn.encode(WireFormat::Msgpack), plain);
        assert_eq!(
            Transaction::decode(&plain, WireFormat::Msgpack).unwrap(),
            payment()
        );

        // An explicit zero on the wire, which a canonical encoder would omit, decodes as None.
        let WireValue::Map(mut entries) = decode_msgpack(&plain).unwrap() else {
            panic!("not a map");
        };
        entries.push((
            WireValue::String("rekey".into()),
            WireValue::Bytes(vec![0; 32]),
        ));
        let decoded = Transaction::decode(
            &WireValue::Map(entries).encode(WireFormat::Msgpack),
            WireFormat::Msgpack,
        )
        .unwrap();
        assert_eq!(decoded.header.rekey_to, None);

        // A set value round-trips, and a lease must be 32 bytes.
        let mut leased = payment();
        leased.header.lease = Some([7; 32]);
        leased.header.rekey_to = Some(address(9));
        for format in [WireFormat::Json, WireFormat::Msgpack] {
            assert_eq!(
                Transaction::decode(&leased.encode(format), format).unwrap(),
                leased
            );
        }
        let short = WireValue::Map(vec![(
            WireValue::String("lx".into()),
            WireValue::Bytes(vec![7; 31]),
        )]);
        assert!(
            TransactionHeader::decode(&short.encode(WireFormat::Msgpack), WireFormat::Msgpack)
                .is_err()
        );
    }

    #[test]
    fn transaction_encoding() {
        // "TX" followed by the canonical encoding: the bytes the sender signs.
        let signed = [b"TX".as_slice(), &payment().encode(WireFormat::Msgpack)].concat();
        assert_eq!(base64_encode(&signed), "VFiKo2FtdM0TiKNmZWXNA+iiZnZko2dlbqx0ZXN0bmV0LXYxLjCiZ2jEIAcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISIjJCUmomx2zQRMpG5vdGXEBWhlbGxvo3JjdsQgAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgKjc25kxCABAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAaR0eXBlo3BheQ==");
        assert_eq!(
            transaction_id(&payment()),
            "XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA"
        );
        assert_eq!(
            transaction_id(&app_call()),
            "VIG7ILRDBZNQ7UN2LOVY5TDFFV3DAZZJ52U5THGSWSU34VLQ2A7Q"
        );
    }

    #[test]
    fn grouped_transaction_encoding() {
        // With the group ID that go-algorand assigned to the two, which encodes as "grp".
        let group = Sha512_256Digest::try_from(
            &base64_decode("AGq2N6pWeHvs+e+xD34eNIl2j84//1c8LYbSSb/4TvM=").unwrap()[..],
        )
        .unwrap();
        let mut grouped = [payment(), app_call()];
        assert_eq!(Transaction::group_id(&grouped).unwrap(), group);
        assert_eq!(Transaction::assign_group(&mut grouped).unwrap(), group);
        assert_eq!(Transaction::check_group(&grouped).unwrap(), group);
        assert_eq!(grouped[0].header.group, Some(group));
        let ids: Vec<_> = grouped.iter().map(transaction_id).collect();
        assert_eq!(
            ids,
            [
                "Y7P2RMRZFYSVLVTNFOUMIE4DNQCMDTSUL3BSUDJM3VD5LCJZMREA",
                "32MORVWLMYAMJCU2VSHKFY3JUCABHCFQJVBHLQXVMA4XUGQGCJBA"
            ]
        );
        assert_eq!(
            grouped[0].signing_bytes(),
            [b"TX".as_slice(), &grouped[0].encode(WireFormat::Msgpack)].concat()
        );
        assert_eq!(grouped[0].id().to_string(), ids[0]);
    }

    /// A block whose header sets most fields, holding the grouped payment and application call.
    /// The application call issued a payment and an application call, which issued a payment.
    const BLOCK: &str = concat!(
        "3gAYomJpCqRlYXJuAaJmY80LuKRmZWVzxCAGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBgYGBqRmcmFjA6NnZW6sdGVz",
        "dG5ldC12MS4womdoxCAHCAkKCwwNDg8QERITFBUWFxgZGhscHR4fICEiIyQlJqpwYXJ0dXBkYWJzkcQgCAgICAgICAgICAgI",
        "CAgICAgICAgICAgICAgICAgICAiicHDNBdykcHJldsQgAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISKncHJldjUx",
        "MsRAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAKVwcm90",
        "b9lZaHR0cHM6Ly9naXRodWIuY29tL2FsZ29yYW5kZm91bmRhdGlvbi9zcGVjcy90cmVlLzIzNmRjYzE4YzljNTA3ZDc5NDgx",
        "M2FiNzY4ZTQ2N2VhNDJkMWI0ZDmjcHJwxCAFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBaRyYXRlAqNybmQqpnJ3",
        "Y2Fscs4AB6Ego3J3ZMQgBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwekc2VlZMQgCQoLDA0ODxAREhMUFRYXGBka",
        "GxwdHh8gISIjJCUmJyijc3B0gQCDoW7NAQChdAehdsQDAQIDonRjzQPoonRzzmVT8QCjdHhuxCAEBQYHCAkKCwwNDg8QERIT",
        "FBUWFxgZGhscHR4fICEiI6Z0eG4yNTbEIAUGBwgJCgsMDQ4PEBESExQVFhcYGRobHB0eHyAhIiMkpHR4bnOSg6NoZ2nDo3Np",
        "Z8RAAQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAKN0eG6J",
        "o2FtdM0TiKNmZWXNA+iiZnZko2dycMQgAGq2N6pWeHvs+e+xD34eNIl2j84//1c8LYbSSb/4TvOibHbNBEykbm90ZcQFaGVs",
        "bG+jcmN2xCACAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAqNzbmTEIAEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEB",
        "AQEBAQEBpHR5cGWjcGF5g6JkdIGjaXR4koGjdHhuhqNhbXQBomZ2ZKJsds0ETKNyY3bEIAMDAwMDAwMDAwMDAwMDAwMDAwMD",
        "AwMDAwMDAwMDAwMDo3NuZMQgRQ4jQybqi6n0LLXyUR/cn7ICU608yWidhte5yyu9fn+kdHlwZaNwYXmComR0gaNpdHiRgaN0",
        "eG6FomZ2ZKJsds0ETKNyY3bEIAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEo3NuZMQg3usuJVv8nreOGHrvY/2M",
        "kFGqFFN83ZgC+OknQyk/xI+kdHlwZaNwYXmjdHhuhaRhcGlkY6JmdmSibHbNBEyjc25kxCBFDiNDJuqLqfQstfJRH9yfsgJT",
        "rTzJaJ2G17nLK71+f6R0eXBlpGFwcGyjc2lnxEACAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
        "AAAAAAAAAAAAAAAAAAAAAAAAAAAAo3R4boikYXBhYZHEA2FyZ6RhcGlkzQTSo2ZlZc0H0KJmdmSjZ3JwxCAAarY3qlZ4e+z5",
        "77EPfh40iXaPzj//VzwthtJJv/hO86Jsds0ETKNzbmTEIAMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDpHR5cGWk",
        "YXBwbA==",
    );

    #[test]
    fn block() {
        let data = base64_decode(BLOCK).unwrap();
        let block = Block::decode(&data, WireFormat::Msgpack).unwrap();
        assert_eq!(block.encode(WireFormat::Msgpack), data);
        let header_hash = hash("BH", &block.block_header.encode(WireFormat::Msgpack));
        assert_eq!(
            BlockHash(header_hash.0).to_string(),
            "blk-FM5OYOMOPIKNBL4K7H2RQDARIQ3WRWEIA3O6UUZZROQF2MWG3H4Q"
        );
        assert_eq!(block.block_header.genesis_hash, digest(7));
        assert_eq!(block.hash(), BlockHash(header_hash.0));
        assert_eq!(block.block_header.hash(), BlockHash(header_hash.0));
        assert_eq!(
            hex(&block.block_header.hash_512()),
            "30711b74e39658741495e71fb0a5f7445fc4f7bfd98e900b59e0c522e3ba9c94c15fa699bd95d38ce80e96390ec7263d458b2d0dddf27f7463875d44cae146b1"
        );
        assert_eq!(
            block.transactions[0].hash().to_string(),
            "XBF6ZZXL2SYK4ELN5ZNZRORMBEUSXRFSCBY6UG2IYLJKJIYSGQXQ"
        );
        assert_eq!(
            block.payset_commit_flat().to_string(),
            "J34DQM3YAKSP74AOTX6UR7NBTSDM7XG5OQLHRSWSCGCV42U3OHXQ"
        );
        let (signed, apply_data) = block
            .block_header
            .decode_signed_transaction(&block.transactions[0])
            .unwrap();
        let encoded = block
            .block_header
            .encode_signed_transaction(&signed, &apply_data)
            .unwrap();
        assert_eq!(encoded, block.transactions[0]);
    }
}

#[test]
fn on_completion() {
    let mut call = ApplicationCallTxnFields {
        on_completion: OnCompletion::OptIn,
        application_id: 7,
        ..Default::default()
    };
    let wire = |c: &ApplicationCallTxnFields| {
        let txn = Transaction {
            fields: TransactionFields::ApplicationCall(c.clone()),
            ..Default::default()
        };
        decode_msgpack(&txn.encode(WireFormat::Msgpack)).unwrap()
    };
    assert_eq!(wire(&call).get("apan"), Some(&WireValue::Uint(1)));
    assert_eq!(
        ApplicationCallTxnFields::decode(&call.encode(WireFormat::Msgpack), WireFormat::Msgpack)
            .unwrap(),
        call
    );
    // NoOp is the zero value, so it is omitted.
    call.on_completion = OnCompletion::NoOp;
    assert_eq!(wire(&call).get("apan"), None);
    // A value not listed is kept.
    let future = Transaction::decode(br#"{"apan":9,"type":"appl"}"#, WireFormat::Json).unwrap();
    let TransactionFields::ApplicationCall(future) = future.fields else {
        panic!("not an application call");
    };
    assert_eq!(future.on_completion, OnCompletion::from(9));
    assert_eq!(future.on_completion.value(), 9);
    assert_eq!(future.on_completion.to_string(), "9");
    assert_eq!(
        OnCompletion::DeleteApplication.to_string(),
        "DeleteApplication"
    );
}

#[test]
fn rest_model_base64_fields_decode_to_bytes() {
    let response = CompileResponse {
        hash: String::new(),
        result: Bytes(vec![1, 2, 3]),
        sourcemap: None,
    };
    let json = br#"{"hash":"","result":"AQID"}"#;
    assert_eq!(
        CompileResponse::decode(json, WireFormat::Json).unwrap(),
        response
    );
    assert_eq!(
        CompileResponse::decode(&response.encode(WireFormat::Json), WireFormat::Json).unwrap(),
        response
    );

    let state =
        TealValue::decode(br#"{"bytes":"AQID","type":1,"uint":0}"#, WireFormat::Json).unwrap();
    assert_eq!(state.bytes, Bytes(vec![1, 2, 3]));
    let delta = EvalDelta::decode(br#"{"action":1,"bytes":"BAUG"}"#, WireFormat::Json).unwrap();
    assert_eq!(delta.bytes, Some(Bytes(vec![4, 5, 6])));
}

#[test]
fn rest_model_required_and_optional_fields() {
    let json = r#"{"address": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAY5HFKQ", "amount": 18446744073709551615,
        "amount-without-pending-rewards": 1, "min-balance": 100000, "pending-rewards": 0, "rewards": 0,
        "round": 10, "status": "Offline", "total-apps-opted-in": 0, "total-assets-opted-in": 0,
        "total-created-apps": 0, "total-created-assets": 0, "unknown-field": [1, 2]}"#;
    let account = Account::decode(json.as_bytes(), WireFormat::Json).unwrap();
    assert_eq!(account.amount, u64::MAX);
    assert_eq!(account.auth_addr, None);
    assert_eq!(
        Account::decode(&account.encode(WireFormat::Json), WireFormat::Json).unwrap(),
        account
    );

    let error = Account::decode(br#"{"address": "x"}"#, WireFormat::Json).unwrap_err();
    assert_eq!(error.path().first().map(String::as_str), Some("Account"));
}

/// A transport that records requests and returns a fixed response.
#[derive(Clone)]
struct StubTransport {
    requests: Arc<Mutex<Vec<HttpRequest>>>,
    response: HttpResponse,
}

impl StubTransport {
    fn new(status: u16, body: Vec<u8>) -> Self {
        StubTransport {
            requests: Arc::default(),
            response: HttpResponse {
                status,
                headers: vec![],
                body,
            },
        }
    }

    fn last(&self) -> HttpRequest {
        self.requests
            .lock()
            .unwrap()
            .last()
            .cloned()
            .expect("no request")
    }
}

impl HttpTransport for StubTransport {
    fn send(&self, request: HttpRequest) -> BoxFuture<'_, Result<HttpResponse, TransportError>> {
        self.requests.lock().unwrap().push(request);
        let response = self.response.clone();
        std::boxed::Box::pin(async move { Ok(response) })
    }
}

fn query(pairs: &[(&str, &str)]) -> Vec<(String, String)> {
    pairs
        .iter()
        .map(|(k, v)| (k.to_string(), v.to_string()))
        .collect()
}

mod clients {
    use super::*;

    #[test]
    fn msgpack_operation() {
        let block = Block {
            block_header: BlockHeader {
                genesis_id: "testnet-v1.0".into(),
                round: 42,
                ..Default::default()
            },
            ..Default::default()
        };
        let body = WireValue::Map(vec![(
            WireValue::String("block".into()),
            block.to_wire(WireContext::new(WireFormat::Msgpack)),
        )])
        .encode(WireFormat::Msgpack);
        let transport = StubTransport::new(200, body);
        let client = AlgodClient::with_transport(transport.clone());

        let response = block_on(client.block(42, Default::default())).unwrap();
        assert_eq!(response.block.block_header.round, 42);
        assert_eq!(response.block.block_header.genesis_id, "testnet-v1.0");
        assert_eq!(response.cert, None);
        assert_eq!(transport.last().path, "/v2/blocks/42");
        assert_eq!(transport.last().query, query(&[("format", "msgpack")]));
    }

    #[test]
    fn json_operation_and_error() {
        let transport = StubTransport::new(404, br#"{"message": "no such account"}"#.to_vec());
        let client = AlgodClient::with_transport(transport.clone());
        let params = AccountInformationParams {
            exclude: Some(vec![AccountInformationExclude::All]),
        };
        match block_on(client.account_information(Address::ZERO, params)) {
            Err(Error::Api(e)) => {
                assert_eq!(e.status, 404);
                assert_eq!(e.message.as_deref(), Some("no such account"));
            }
            other => panic!("expected an API error, got {:?}", other.map(|_| ())),
        }
        assert_eq!(
            transport.last().path,
            format!("/v2/accounts/{}", Address::ZERO)
        );
        // Account information is JSON only: its msgpack form is a different structure.
        assert_eq!(transport.last().query, query(&[("exclude", "all")]));

        // Transaction and group IDs are base32 in the path.
        let id: Sha512_256Digest = "XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA"
            .parse()
            .unwrap();
        let _ = block_on(client.ledger_state_delta_for_transaction_group(id));
        assert_eq!(
            transport.last().path,
            "/v2/deltas/txn/group/XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA"
        );
        let _ = block_on(client.pending_transaction_information(id));
        assert_eq!(
            transport.last().path,
            format!("/v2/transactions/pending/{}", id)
        );
    }

    #[test]
    fn compile_response_is_decoded() {
        let transport = StubTransport::new(200, br#"{"hash":"abc","result":"AQID"}"#.to_vec());
        let client = AlgodClient::with_transport(transport.clone());
        let response =
            block_on(client.teal_compile(b"#pragma version 8", Default::default())).unwrap();
        assert_eq!(response.result, Bytes(vec![1, 2, 3]));
        assert_eq!(transport.last().path, "/v2/teal/compile");
    }

    #[test]
    fn raw_body() {
        let transport = StubTransport::new(200, br#"{"txId": "abc"}"#.to_vec());
        let client = AlgodClient::with_transport(transport.clone());
        let response = block_on(client.raw_transaction(vec![1, 2, 3], Default::default())).unwrap();
        assert_eq!(response.tx_id, "abc");
        let request = transport.last();
        assert_eq!(request.method, Method::Post);
        assert_eq!(request.body, Some(vec![1, 2, 3]));
        assert_eq!(
            request.headers,
            query(&[("Content-Type", "application/x-binary")])
        );
    }

    #[test]
    fn indexer_query() {
        use algorand_indexer::{IndexerClient, SearchForTransactionsParams, TxType};
        let transport =
            StubTransport::new(200, br#"{"current-round": 5, "transactions": []}"#.to_vec());
        let client = IndexerClient::with_transport(transport.clone());
        let id: Sha512_256Digest = "XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA"
            .parse()
            .unwrap();
        let params = SearchForTransactionsParams {
            note_prefix: Some(Bytes(vec![1, 2])),
            tx_type: Some(TxType::Pay),
            txid: Some(id),
            ..Default::default()
        };
        let response = block_on(client.search_for_transactions(params)).unwrap();
        assert_eq!(response.current_round, 5);
        assert_eq!(transport.last().path, "/v2/transactions");
        assert_eq!(
            transport.last().query,
            query(&[
                ("note-prefix", "AQI="),
                ("tx-type", "pay"),
                ("txid", &id.to_string())
            ])
        );
        let _ = block_on(client.lookup_transaction(id));
        assert_eq!(transport.last().path, format!("/v2/transactions/{}", id));
    }

    #[test]
    fn url_and_path_encoding() {
        let request = HttpRequest {
            path: format!("/v2/applications/1/box/{}", path_component("a/b c")),
            query: query(&[("name", "b64:A+/="), ("x y", "1")]),
            ..Default::default()
        };
        assert_eq!(
            request.url("http://localhost:4001/"),
            "http://localhost:4001/v2/applications/1/box/a%2Fb%20c?name=b64%3AA%2B%2F%3D&x%20y=1"
        );
    }
}

mod protocol {
    use super::*;

    fn hex_decode(s: &str) -> Vec<u8> {
        (0..s.len())
            .step_by(2)
            .map(|i| u8::from_str_radix(&s[i..i + 2], 16).unwrap())
            .collect()
    }

    #[test]
    fn hash_ids_and_signing_preimages() {
        assert_eq!(HashId::Transaction.as_str(), "TX");
        assert_eq!(HashId::SignedTxnInBlock.as_str(), "STIB");
        assert_eq!(HashId::PostQuantumDelegatedProgram.as_str(), "PQProgram");
        assert_eq!(HashId::ProgramData.as_str(), "ProgData");
        assert_eq!(HashId::ALL.len(), 48);
        assert_eq!(
            message_signing_bytes(b"hello"),
            [b"MX".as_slice(), b"hello"].concat()
        );
        assert_eq!(
            program_signing_bytes(&[1, 2]),
            [b"Program".as_slice(), &[1, 2]].concat()
        );
        assert_eq!(
            multisig_program_signing_bytes(address(1), &[3]),
            [b"MsigProgram".as_slice(), &[1; 32], &[3]].concat()
        );
        assert_eq!(
            salted_key_program_signing_bytes(address(2), &[4]),
            [b"PQProgram".as_slice(), &[2; 32], &[4]].concat()
        );
        assert_eq!(
            teal_sign_data(&[5], address(3)),
            [b"ProgData".as_slice(), &[3; 32], &[5]].concat()
        );
        assert_eq!(
            logic_signature_address(&[0x02, 0x81, 0x01]).to_string(),
            "SD6A2TRYEWVFHIQH6LV4QIVUBQGCUWGBD4ZT3NZ6QFQAHTJ4YONDPBJSZA"
        );
    }

    #[test]
    fn derived_addresses() {
        assert_eq!(
            app_address(1).to_string(),
            "WCS6TVPJRBSARHLN2326LRU5BYVJZUKI2VJ53CAWKYYHDE455ZGKANWMGM"
        );
        assert_eq!(
            app_address(1234).to_string(),
            "IUHCGQZG5KF2T5BMWXZFCH64T6ZAEU5NHTEWRHMG2644WK55PZ7Z34FAKM"
        );
        assert_eq!(
            state_proof_sender().to_string(),
            "XM6FEYVJ2XDU2IBH4OT6VZGW75YM63CM4TC6AV6BD3JZXFJUIICYTVB5EU"
        );
        assert_eq!(
            multisig_address(1, 1, &[[1u8; 32], [2u8; 32]])
                .unwrap()
                .to_string(),
            "CLZXBRSY2KVHSQ4TRXRQBEZWPTTWLJ2LQIQZHDY27YIHBXQOON6CC4O7F4"
        );
        assert_eq!(
            multisig_address(1, 2, &[[10u8; 32], [11u8; 32], [12u8; 32]])
                .unwrap()
                .to_string(),
            "GYQBV3HQDFT7AMHJZR6Y7ZNU2KXPPZY3XS7V4HSRF3L5MC6JWZPX4PE26Y"
        );
        assert!(multisig_address(2, 1, &[[1u8; 32]]).is_err());
        assert!(multisig_address(1, 2, &[[1u8; 32]]).is_err());
        assert!(multisig_address(1, 40, &[[1u8; 32]]).is_err());
    }

    #[test]
    fn edwards25519_point_predicate() {
        for (encoded, valid) in [
            (
                "5866666666666666666666666666666666666666666666666666666666666666",
                true,
            ),
            (
                "0100000000000000000000000000000000000000000000000000000000000000",
                true,
            ),
            (
                "0100000000000000000000000000000000000000000000000000000000000080",
                true,
            ),
            (
                "edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
                true,
            ),
            (
                "efffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
                false,
            ),
        ] {
            assert_eq!(
                is_edwards25519_point(&hex_decode(encoded)),
                valid,
                "{encoded}"
            );
        }
        assert!(!is_edwards25519_point(&[]));
        assert!(!is_edwards25519_point(&[0u8; 31]));
    }

    #[test]
    fn salted_addresses_and_canonical_salt() {
        let program = [0x02, 0x81, 0x01];
        assert_eq!(
            salted_address(SigScheme::LOGIC_SIG, 1, &program).to_string(),
            "7YFBCWMMRGDBDM6VRV7YSK4TNOJK46BJHT26DKBOQALMSW6LC4PT2JVDRQ"
        );
        assert_eq!(
            salted_address(SigScheme::LOGIC_SIG, 0, &[0x02, 0x81, 0x00]).to_string(),
            "ZTVEN2GVT6W3DYVZT5KO4PSY7AXRSFGUIKLH4YD4KGZTFYKBP2RWDRXDIQ"
        );
        let (salt, addr) = canonical_address_salt(SigScheme::LOGIC_SIG, &program).unwrap();
        assert_eq!(salt, 1);
        assert_eq!(
            addr.to_string(),
            "7YFBCWMMRGDBDM6VRV7YSK4TNOJK46BJHT26DKBOQALMSW6LC4PT2JVDRQ"
        );
        assert!(addr.is_off_ed25519_curve());
        assert!(!salted_address(SigScheme::LOGIC_SIG, 0, &program).is_off_ed25519_curve());
        assert_eq!(SigScheme::FALCON_1024.public_key_size(), Some(1793));
        assert_eq!(SigScheme::FALCON_1024.max_signature_size(), Some(1423));
        assert_eq!(SigScheme::FALCON_512.public_key_size(), Some(897));
        assert_eq!(SigScheme::FALCON_512.max_signature_size(), Some(713));
    }

    #[test]
    fn transaction_inner_id() {
        let parent = Sha512_256Digest(std::array::from_fn(|i| i as u8));
        assert_eq!(
            Transaction::default().inner_id(parent, 3).to_string(),
            "CANC6TKQ43O2HY57BUCUMHKAN75Y5CEM65ELB5ZXU225KTX6DMPA"
        );
        assert_eq!(
            Transaction::default().id().to_string(),
            "JIR76ZOIIUNN3VXM5QFNR7X2LOGYBBM3JQHGCNP5NC72KLEJSMPA"
        );
        assert_eq!(
            Transaction::default().id_without_group().to_string(),
            Transaction::default().id().to_string()
        );
    }

    #[test]
    fn empty_payset_commitments() {
        assert_eq!(
            payset_commit_flat::<SignedTransactionInBlock>(&[]).to_string(),
            "WRS2VL2OQ5LPWBYLNBCZV3MEQ4DACSRDES6IUKHGOWYQERJRWC5A"
        );
        assert_eq!(
            payset_commit_genesis::<SignedTransactionInBlock>(&[]).to_string(),
            "E54GFMNS2LISPG5VUGOQ3B2RR7TRKAHRE24LUM3HOW6TJGQ6PNZQ"
        );
    }

    #[test]
    fn genesis_hash() {
        let mut a1 = [0u8; 32];
        let mut a2 = [0u8; 32];
        a1[0] = 1;
        a2[0] = 2;
        let genesis = Genesis {
            id: "v1.0".into(),
            network: "testnet".into(),
            protocol: "vX".into(),
            rewards_pool: Address(a2).to_string(),
            fee_sink: Address(a1).to_string(),
            timestamp: 123,
            allocations: vec![GenesisAllocation {
                address: Address(a1),
                comment: "c".into(),
                state: GenesisAccountData {
                    status: 2,
                    micro_algos: 5,
                    ..Default::default()
                },
            }],
            ..Default::default()
        };
        assert_eq!(
            genesis.hash().to_string(),
            "4NOADS5JIXWQYAMMB3RF2QBPOMKFWZXFXDLJZEYBVVOE2JX2JO4Q"
        );
        assert_eq!(
            Genesis::default().hash().to_string(),
            "6MPPY6S5D3SO6ZZTPHNHLFNWTLB64FXYZST5D6CLZ35FECKYGYWA"
        );
        let empty_fields = Genesis {
            comment: Some(String::new()),
            devmode: Some(false),
            ..Default::default()
        };
        assert_eq!(empty_fields.hash(), Genesis::default().hash());
    }

    #[test]
    fn multisig_and_salted_key_methods() {
        let msig = MultisigSignature {
            version: 1,
            threshold: 1,
            subsignatures: vec![
                MultisigSubsig {
                    public_key: Bytes(vec![1; 32]),
                    signature: Bytes(vec![9; 64]),
                },
                MultisigSubsig {
                    public_key: Bytes(vec![2; 32]),
                    signature: Bytes::default(),
                },
            ],
        };
        assert_eq!(
            msig.address().unwrap().to_string(),
            "CLZXBRSY2KVHSQ4TRXRQBEZWPTTWLJ2LQIQZHDY27YIHBXQOON6CC4O7F4"
        );
        assert_eq!(msig.signature_count(), 1);
        let mut other = msig.clone();
        other.subsignatures[0].signature = Bytes::default();
        other.subsignatures[1].signature = Bytes(vec![8; 64]);
        let merged = msig.merge(&other).unwrap();
        assert_eq!(merged.signature_count(), 2);
        assert_eq!(merged.subsignatures[0].signature, Bytes(vec![9; 64]));
        assert_eq!(merged.subsignatures[1].signature, Bytes(vec![8; 64]));

        let program = Bytes(vec![0x02, 0x81, 0x01]);
        let lsig = LogicSignature {
            logic: program.clone(),
            ..Default::default()
        };
        assert_eq!(
            lsig.program_address().to_string(),
            "SD6A2TRYEWVFHIQH6LV4QIVUBQGCUWGBD4ZT3NZ6QFQAHTJ4YONDPBJSZA"
        );
        assert_eq!(
            lsig.program_signing_bytes(),
            program_signing_bytes(&program)
        );

        let salted = SaltedKeySignature {
            scheme: Bytes(SigScheme::LOGIC_SIG.as_bytes().to_vec()),
            salt: 1,
            public_key: program,
            signature: Bytes::default(),
        };
        assert_eq!(
            salted.address().unwrap().to_string(),
            "7YFBCWMMRGDBDM6VRV7YSK4TNOJK46BJHT26DKBOQALMSW6LC4PT2JVDRQ"
        );
        assert!(salted.is_logic_sig());
    }

    #[test]
    fn signed_transaction_authorizer_and_multisig_merge() {
        let txn = Transaction {
            header: TransactionHeader {
                sender: address(1),
                ..Default::default()
            },
            ..Default::default()
        };
        let unsigned = SignedTransaction {
            transaction: txn.clone(),
            ..Default::default()
        };
        assert_eq!(unsigned.authorizer(), address(1));
        let rekeyed = SignedTransaction {
            auth_addr: Some(address(9)),
            ..unsigned.clone()
        };
        assert_eq!(rekeyed.authorizer(), address(9));
        assert_eq!(unsigned.id(), txn.id());
        assert_eq!(unsigned.signing_bytes(), txn.signing_bytes());

        let msig_a = MultisigSignature {
            version: 1,
            threshold: 1,
            subsignatures: vec![
                MultisigSubsig {
                    public_key: Bytes(vec![1; 32]),
                    signature: Bytes(vec![9; 64]),
                },
                MultisigSubsig {
                    public_key: Bytes(vec![2; 32]),
                    signature: Bytes::default(),
                },
            ],
        };
        let mut msig_b = msig_a.clone();
        msig_b.subsignatures[0].signature = Bytes::default();
        msig_b.subsignatures[1].signature = Bytes(vec![8; 64]);
        let a = SignedTransaction {
            signature: Some(Signature::Msig(msig_a)),
            transaction: txn.clone(),
            auth_addr: None,
        };
        let b = SignedTransaction {
            signature: Some(Signature::Msig(msig_b)),
            transaction: txn,
            auth_addr: None,
        };
        let merged = a.merge_multisig(&b).unwrap();
        let Some(Signature::Msig(msig)) = merged.signature else {
            panic!("not multisig");
        };
        assert_eq!(msig.signature_count(), 2);
    }
}
