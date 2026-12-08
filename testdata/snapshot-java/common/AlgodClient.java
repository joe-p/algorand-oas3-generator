package com.algorand.algosdk.v2.client.common;

import com.algorand.algosdk.v2.client.algod.Metrics;
import com.algorand.algosdk.v2.client.algod.AccountInformation;
import com.algorand.algosdk.v2.client.algod.AccountAssetInformation;
import com.algorand.algosdk.v2.client.algod.GetPendingTransactionsPage;
import com.algorand.algosdk.v2.client.algod.RawTransaction;
import com.algorand.algosdk.crypto.Address;

public class AlgodClient extends Client {

    /**
     * Construct an AlgodClient for communicating with the REST API.
     * @param host using a URI format. If the scheme is not supplied the client will use HTTP.
     * @param port REST server port.
     * @param token authentication token.
     */
    public AlgodClient(String host, int port, String token) {
        super(host, port, token, "X-Algo-API-Token");
    }

    /**
     * Construct an AlgodClient with custom token key for communicating with the REST API.
     * @param host using a URI format. If the scheme is not supplied the client will use HTTP.
     * @param port REST server port.
     * @param token authentication token.
     * @param tokenKey authentication token key.
     */
    public AlgodClient(String host, int port, String token, String tokenKey) {
        super(host, port, token, tokenKey);
    }

    /**
     * Return metrics about algod functioning.
     * /metrics
     */
    public Metrics Metrics() {
        return new Metrics((Client) this);
    }

    /**
     * Given a specific account public key, this call returns the account's status.
     * /v2/accounts/{address}
     */
    public AccountInformation AccountInformation(Address address) {
        return new AccountInformation((Client) this, address);
    }

    /**
     * Get account information about a given asset.
     * /v2/accounts/{address}/assets/{asset-id}
     */
    public AccountAssetInformation AccountAssetInformation(Address address,
            Long assetId) {
        return new AccountAssetInformation((Client) this, address, assetId);
    }

    /**
     * Get a page of pending transactions.
     * /v2/pending
     */
    public GetPendingTransactionsPage GetPendingTransactionsPage() {
        return new GetPendingTransactionsPage((Client) this);
    }

    /**
     * Broadcasts a raw transaction or transaction group to the network.
     * /v2/transactions
     */
    public RawTransaction RawTransaction() {
        return new RawTransaction((Client) this);
    }

}
