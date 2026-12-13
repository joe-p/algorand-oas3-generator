package com.algorand.algosdk.v2.client.model;

import java.util.HashMap;
import java.util.Objects;

import com.algorand.algosdk.v2.client.common.PathResponse;
import com.fasterxml.jackson.annotation.JsonProperty;

/**
 * Encoded block object.
 */
public class BlockResponse extends PathResponse {

    /**
     * Block header data and optional payset of transactions.
     */
    @JsonProperty("block")
    public HashMap<String,Object> block;

    /**
     * Cryptographic certificate proving agreement was reached on a block. Only
     * included when format is msgpack.
     */
    @JsonProperty("cert")
    public HashMap<String,Object> cert;

    @Override
    public boolean equals(Object o) {

        if (this == o) return true;
        if (o == null) return false;

        BlockResponse other = (BlockResponse) o;
        if (!Objects.deepEquals(this.block, other.block)) return false;
        if (!Objects.deepEquals(this.cert, other.cert)) return false;

        return true;
    }
}
