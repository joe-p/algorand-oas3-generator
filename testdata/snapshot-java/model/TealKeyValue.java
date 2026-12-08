package com.algorand.algosdk.v2.client.model;

import java.util.Objects;

import com.algorand.algosdk.v2.client.common.PathResponse;
import com.fasterxml.jackson.annotation.JsonProperty;

public class TealKeyValue extends PathResponse {

    @JsonProperty("key")
    public String key;

    @Override
    public boolean equals(Object o) {

        if (this == o) return true;
        if (o == null) return false;

        TealKeyValue other = (TealKeyValue) o;
        if (!Objects.deepEquals(this.key, other.key)) return false;

        return true;
    }
}
