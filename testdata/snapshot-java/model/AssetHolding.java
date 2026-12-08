package com.algorand.algosdk.v2.client.model;

import java.util.Objects;

import com.algorand.algosdk.v2.client.common.PathResponse;
import com.fasterxml.jackson.annotation.JsonProperty;

public class AssetHolding extends PathResponse {

    /**
     * number of units held
     */
    @JsonProperty("amount")
    public Long amount;

    /**
     * asset ID of the holding
     */
    @JsonProperty("asset-id")
    public Long assetId;

    @Override
    public boolean equals(Object o) {

        if (this == o) return true;
        if (o == null) return false;

        AssetHolding other = (AssetHolding) o;
        if (!Objects.deepEquals(this.amount, other.amount)) return false;
        if (!Objects.deepEquals(this.assetId, other.assetId)) return false;

        return true;
    }
}
