package com.algorand.algosdk.v2.client.model;

import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

import com.algorand.algosdk.crypto.Address;
import com.algorand.algosdk.transaction.SignedTransaction;
import com.algorand.algosdk.util.Encoder;
import com.algorand.algosdk.v2.client.common.PathResponse;
import com.fasterxml.jackson.annotation.JsonIgnore;
import com.fasterxml.jackson.annotation.JsonProperty;

/**
 * Account information.
 * Definition:
 * data/basics/userBalance.go : AccountData
 */
public class Account extends PathResponse {

    /**
     * the account public key
     */
    @JsonProperty("address")
    public void address(String address) throws NoSuchAlgorithmException {
        this.address = new Address(address);
    }
    @JsonProperty("address")
    public String address() throws NoSuchAlgorithmException {
        if (this.address != null) {
            return this.address.encodeAsString();
        } else {
            return null;
        }
    }
    public Address address;

    /**
     * (algo) total number of MicroAlgos in the account
     */
    @JsonProperty("amount")
    public Long amount;

    /**
     * byte arguments
     */
    @JsonProperty("args")
    public List<byte[]> args = new ArrayList<byte[]>();
    @JsonIgnore
    public void args(List<String> base64Encoded) {
        this.args = new ArrayList<byte[]>();
        for (String val : base64Encoded) {
            this.args.add(Encoder.decodeFromBase64(val));
        }
    }
    @JsonIgnore
    public List<String> args() {
        ArrayList<String> ret = new ArrayList<String>();
        for (byte[] val : this.args) {
            ret.add(Encoder.encodeToBase64(val));
        }
        return ret; 
    }

    /**
     * assets held
     */
    @JsonProperty("assets")
    public List<AssetHolding> assets = new ArrayList<AssetHolding>();

    /**
     * the address against which signing should be checked
     */
    @JsonProperty("auth-addr")
    public void authAddr(String authAddr) throws NoSuchAlgorithmException {
        this.authAddr = new Address(authAddr);
    }
    @JsonProperty("auth-addr")
    public String authAddr() throws NoSuchAlgorithmException {
        if (this.authAddr != null) {
            return this.authAddr.encodeAsString();
        } else {
            return null;
        }
    }
    public Address authAddr;

    /**
     * a key-value store
     */
    @JsonProperty("key-value")
    public List<TealKeyValue> keyValue = new ArrayList<TealKeyValue>();

    /**
     * last proposed round
     */
    @JsonProperty("last-proposed")
    public Long lastProposed;

    /**
     * participation keys
     */
    @JsonProperty("participation")
    public AccountParticipation participation;

    /**
     * a pending transaction
     */
    @JsonProperty("pending")
    public SignedTransaction pending;

    /**
     * delegation status
     */
    @JsonProperty("status")
    public Enums.Status status;

    /**
     * a transaction id
     */
    @JsonProperty("txn-id")
    public String txnId;

    @Override
    public boolean equals(Object o) {

        if (this == o) return true;
        if (o == null) return false;

        Account other = (Account) o;
        if (!Objects.deepEquals(this.address, other.address)) return false;
        if (!Objects.deepEquals(this.amount, other.amount)) return false;
        if (!Objects.deepEquals(this.args, other.args)) return false;
        if (!Objects.deepEquals(this.assets, other.assets)) return false;
        if (!Objects.deepEquals(this.authAddr, other.authAddr)) return false;
        if (!Objects.deepEquals(this.keyValue, other.keyValue)) return false;
        if (!Objects.deepEquals(this.lastProposed, other.lastProposed)) return false;
        if (!Objects.deepEquals(this.participation, other.participation)) return false;
        if (!Objects.deepEquals(this.pending, other.pending)) return false;
        if (!Objects.deepEquals(this.status, other.status)) return false;
        if (!Objects.deepEquals(this.txnId, other.txnId)) return false;

        return true;
    }
}
