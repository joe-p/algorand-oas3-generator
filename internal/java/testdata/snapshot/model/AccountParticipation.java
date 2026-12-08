package com.algorand.algosdk.v2.client.model;

import java.util.Objects;

import com.algorand.algosdk.util.Encoder;
import com.algorand.algosdk.v2.client.common.PathResponse;
import com.fasterxml.jackson.annotation.JsonProperty;

public class AccountParticipation extends PathResponse {

    /**
     * root participation public key
     */
    @JsonProperty("vote-key")
    public void voteKey(String base64Encoded) {
        this.voteKey = Encoder.decodeFromBase64(base64Encoded);
    }
    public String voteKey() {
        return Encoder.encodeToBase64(this.voteKey);
    }
    public byte[] voteKey;

    @Override
    public boolean equals(Object o) {

        if (this == o) return true;
        if (o == null) return false;

        AccountParticipation other = (AccountParticipation) o;
        if (!Objects.deepEquals(this.voteKey, other.voteKey)) return false;

        return true;
    }
}
