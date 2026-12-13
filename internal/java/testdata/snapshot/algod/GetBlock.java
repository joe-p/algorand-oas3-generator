package com.algorand.algosdk.v2.client.algod;

import com.algorand.algosdk.v2.client.common.Client;
import com.algorand.algosdk.v2.client.common.HttpMethod;
import com.algorand.algosdk.v2.client.common.Query;
import com.algorand.algosdk.v2.client.common.QueryData;
import com.algorand.algosdk.v2.client.common.Response;
import com.algorand.algosdk.v2.client.model.BlockResponse;


/**
 * Get the block for the given round. JSON encoding is lossy for full blocks:
 * non-UTF-8 bytes in application logs (dt.lg), state delta keys and values (dt.gd,
 * dt.ld), and asset parameters (apar.an, apar.un, apar.au), including inside inner
 * transactions, are replaced with U+FFFD (and distinct binary map keys can
 * collide), and the block certificate (cert) is omitted. Use format=msgpack for
 * lossless encoding.
 * /v2/blocks/{round}
 */
public class GetBlock extends Query {

    private Long round;

    /**
     * @param round A round number.
     */
    public GetBlock(Client client, Long round) {
        super(client, new HttpMethod("get"));
        addQuery("format", "msgpack");
        this.round = round;
    }

    /**
     * If true, only the block header (exclusive of payset or certificate) may be
     * included in response.
     */
    public GetBlock headerOnly(Boolean headerOnly) {
        addQuery("header-only", String.valueOf(headerOnly));
        return this;
    }

   /**
    * Execute the query.
    * @return the query response object.
    * @throws Exception
    */
    @Override
    public Response<BlockResponse> execute() throws Exception {
        Response<BlockResponse> resp = baseExecute();
        resp.setValueType(BlockResponse.class);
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
    public Response<BlockResponse> execute(String[] headers, String[] values) throws Exception {
        Response<BlockResponse> resp = baseExecute(headers, values);
        resp.setValueType(BlockResponse.class);
        return resp;
    }

    protected QueryData getRequestString() {
        if (this.round == null) {
            throw new RuntimeException("round is not set. It is a required parameter.");
        }
        addPathSegment(String.valueOf("v2"));
        addPathSegment(String.valueOf("blocks"));
        addPathSegment(String.valueOf(round));

        return qd;
    }
}
