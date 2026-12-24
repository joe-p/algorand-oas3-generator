//! A client for the indexer REST API, IndexerClient, and its models.
//!
//! The rest of the runtime is in the re-exported algorand_http and algorand_protocol crates.

#![no_std]

extern crate alloc;

mod client;
mod models;

pub use algorand_http;
pub use algorand_protocol;

#[cfg(feature = "reqwest")]
pub use algorand_http::ReqwestTransport;
pub use algorand_http::{
    ApiError, BoxFuture, Error, HttpRequest, HttpResponse, HttpTransport, Method, TransportError,
};
pub use algorand_protocol::{
    app_address, canonical_address_salt, canonical_bytes, hash_bytes, hash_sha256, hash_sha512,
    inner_transaction_id, is_edwards25519_point, logic_signature_address, message_signing_bytes,
    multisig_address, multisig_program_signing_bytes, payset_commit_flat, payset_commit_genesis,
    program_signing_bytes, salted_address, salted_key_program_signing_bytes, special_address,
    state_proof_sender, teal_sign_data, tx_group_id, Address, BlockHash, ByteString, Bytes, HashId,
    Hashable, OpenEnum, ParseError, ProtocolError, Sha512_256Digest, SigScheme, TransactionId,
    UnknownValue, Wire, WireError, WireFormat, WireValue, MAX_TX_GROUP_SIZE, MULTISIG_ADDR_PREFIX,
};

pub use client::*;
pub use models::*;
