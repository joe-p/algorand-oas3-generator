package com.algorand.algosdk.v2.client.algod;

import java.util.Date;

import com.algorand.algosdk.crypto.Address;
import com.algorand.algosdk.util.Encoder;
import com.algorand.algosdk.v2.client.common.Client;
import com.algorand.algosdk.v2.client.common.HttpMethod;
import com.algorand.algosdk.v2.client.common.Query;
import com.algorand.algosdk.v2.client.common.QueryData;
import com.algorand.algosdk.v2.client.common.Response;
import com.algorand.algosdk.v2.client.common.Utils;
import com.algorand.algosdk.v2.client.model.AssetHolding;


/**
 * Get account information about a given asset.
 * /v2/accounts/{address}/assets/{asset-id}
 */
public class AccountAssetInformation extends Query {

    private Address address;
    private Long assetId;

    /**
     * @param address An account public key.
     * @param assetId An asset identifier.
     */
    public AccountAssetInformation(Client client, Address address, Long assetId) {
        super(client, new HttpMethod("get"));
        this.address = address;
        this.assetId = assetId;
    }

    /**
     * Include results after the given time.
     */
    public AccountAssetInformation afterTime(Date afterTime) {
        addQuery("after-time", Utils.getDateString(afterTime));
        return this;
    }

    /**
     * Specifies a prefix which must be contained in the note field.
     */
    public AccountAssetInformation notePrefix(byte[] notePrefix) {
        addQuery("note-prefix", Encoder.encodeToBase64(notePrefix));
        return this;
    }

    /**
     * Round to look up.
     */
    public AccountAssetInformation round(Long round) {
        addQuery("round", String.valueOf(round));
        return this;
    }

   /**
    * Execute the query.
    * @return the query response object.
    * @throws Exception
    */
    @Override
    public Response<AssetHolding> execute() throws Exception {
        Response<AssetHolding> resp = baseExecute();
        resp.setValueType(AssetHolding.class);
        return resp;
    }

   /**
    * Execute the query with custom headers, there must be an equal number of keys and values
    * or else an error will be generated.
    * @param headers an array of header keys
    * @param values an array of header values
    * @return the query response object.
    * @throws Exception
    */
    @Override
    public Response<AssetHolding> execute(String[] headers, String[] values) throws Exception {
        Response<AssetHolding> resp = baseExecute(headers, values);
        resp.setValueType(AssetHolding.class);
        return resp;
    }

    protected QueryData getRequestString() {
        if (this.address == null) {
            throw new RuntimeException("address is not set. It is a required parameter.");
        }
        if (this.assetId == null) {
            throw new RuntimeException("asset-id is not set. It is a required parameter.");
        }
        if (!qd.queries.containsKey("round")) {
            throw new RuntimeException("round is not set. It is a required parameter.");
        }
        addPathSegment(String.valueOf("v2"));
        addPathSegment(String.valueOf("accounts"));
        addPathSegment(String.valueOf(address));
        addPathSegment(String.valueOf("assets"));
        addPathSegment(String.valueOf(assetId));

        return qd;
    }
}
