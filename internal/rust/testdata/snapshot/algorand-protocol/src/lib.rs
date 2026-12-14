//! Algorand's protocol structures, such as blocks and signed transactions, in their
//! canonical encoding, and the runtime that encodes them as JSON and msgpack.

#![no_std]

extern crate alloc;

mod models;
mod runtime;

pub use models::*;
pub use runtime::*;
