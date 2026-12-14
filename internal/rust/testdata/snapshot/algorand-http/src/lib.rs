//! The HTTP runtime that the Algorand REST API clients share.

#![no_std]

extern crate alloc;

mod runtime;

pub use runtime::*;
