//! Algorand's protocol structures, such as blocks and signed transactions, in their
//! canonical encoding, and the runtime that encodes them as JSON and msgpack.

mod models;
pub mod runtime;

pub use models::*;
pub use runtime::*;
