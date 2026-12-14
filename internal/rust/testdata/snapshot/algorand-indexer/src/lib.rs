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
    Address, BlockHash, ByteString, Bytes, OpenEnum, ParseError, Sha512_256Digest, TransactionId,
    UnknownValue, Wire, WireError, WireFormat, WireValue,
};

pub use client::*;
pub use models::*;
