// Verifies that importing AlgorandIndexer alone provides IndexerClient, its models,
// AlgorandHTTP, and AlgorandProtocol runtime types without colliding with AlgorandProtocol models.

import AlgorandIndexer
import Testing

private actor IndexerStubTransport: HTTPTransport {
    private var requests: [HTTPRequest] = []
    private let response: HTTPResponse

    init(status: Int, body: [UInt8]) {
        self.response = HTTPResponse(status: status, headers: [], body: body)
    }

    func send(_ request: HTTPRequest) async throws -> HTTPResponse {
        requests.append(request)
        return response
    }

    func last() -> HTTPRequest {
        requests.last!
    }
}

@Suite("IndexerClient")
struct IndexerClientTests {
    @Test func indexerQuery() async throws {
        let transport = IndexerStubTransport(status: 200, body: Array(#"{"current-round": 5, "transactions": []}"#.utf8))
        let client = IndexerClient(transport: transport)
        let id = try Sha512_256Digest("XHZAISYS3IU6RDD65NYCUELPTXSUPODPAGAC7G3W22AD23WONZLA")
        let params = SearchForTransactionsParams(
            notePrefix: Bytes([1, 2]),
            txType: .pay,
            txid: id
        )
        let response = try await client.searchForTransactions(params: params)
        #expect(response.currentRound == 5)
        var last = await transport.last()
        #expect(last.path == "/v2/transactions")
        #expect(last.query.count == 3)
        #expect(last.query[0] == ("note-prefix", "AQI="))
        #expect(last.query[1] == ("tx-type", "pay"))
        #expect(last.query[2] == ("txid", id.description))

        _ = try? await client.lookupTransaction(txid: id)
        last = await transport.last()
        #expect(last.path == "/v2/transactions/\(id)")
    }

    @Test func indexerTransactionIsUnambiguous() throws {
        let txn = Transaction(fee: 1000, firstValid: 1, lastValid: 2, sender: Address.zero.description)
        #expect(txn.fee == 1000)
    }
}
