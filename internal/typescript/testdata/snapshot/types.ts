/**
 * NOTICE: This file was generated. Editing this file manually is not recommended.
 */

/* eslint-disable no-use-before-define */
import { ensureBigInt, ensureSafeInteger } from '../../../../utils/utils.js';
import { Encodable, Schema } from '../../../../encoding/encoding.js';
import { NamedMapSchema, ArraySchema, Uint64Schema, StringSchema, BooleanSchema, ByteArraySchema, OptionalSchema } from '../../../../encoding/schema/index.js';
import { base64ToBytes } from '../../../../encoding/binarydata.js';
import { Block } from '../../../../types/block.js';
import { LedgerStateDelta } from '../../../../types/statedelta.js';
import { SignedTransaction } from '../../../../signedTransaction.js';
import { Address } from '../../../../encoding/address.js';
import { UntypedValue } from '../../untypedmodel.js';

/**
 * Account information.
 * Definition:
 * data/basics/userBalance.go : AccountData
 */
export class Account implements Encodable {

  private static encodingSchemaValue: Schema | undefined;

  static get encodingSchema(): Schema {
    if (!this.encodingSchemaValue) {
      this.encodingSchemaValue = new NamedMapSchema([]);
      (this.encodingSchemaValue as NamedMapSchema).pushEntries(
        { key: 'address', valueSchema: new StringSchema(), omitEmpty: true },
        { key: 'amount', valueSchema: new Uint64Schema(), omitEmpty: true },
        { key: 'txn-id', valueSchema: new StringSchema(), omitEmpty: true },
        { key: 'args', valueSchema: new OptionalSchema(new ArraySchema(new ByteArraySchema())), omitEmpty: true },
        { key: 'assets', valueSchema: new OptionalSchema(new ArraySchema(AssetHolding.encodingSchema)), omitEmpty: true },
        { key: 'auth-addr', valueSchema: new OptionalSchema(new StringSchema()), omitEmpty: true },
        { key: 'key-value', valueSchema: new OptionalSchema(new ArraySchema(TealKeyValue.encodingSchema)), omitEmpty: true },
        { key: 'last-proposed', valueSchema: new OptionalSchema(new Uint64Schema()), omitEmpty: true },
        { key: 'participation', valueSchema: new OptionalSchema(AccountParticipation.encodingSchema), omitEmpty: true },
        { key: 'pending', valueSchema: new OptionalSchema(SignedTransaction.encodingSchema), omitEmpty: true },
        { key: 'status', valueSchema: new OptionalSchema(new StringSchema()), omitEmpty: true },
      );
    }
    return this.encodingSchemaValue;
  }

  /**
   * the account public key
   */
  public address: string;

  /**
   * (algo) total number of MicroAlgos in the account
   */
  public amount: bigint;

  /**
   * a transaction id
   */
  public txnId: string;

  /**
   * byte arguments
   */
  public args?: Uint8Array[];

  /**
   * assets held
   */
  public assets?: AssetHolding[];

  /**
   * the address against which signing should be checked
   */
  public authAddr?: Address;

  /**
   * a key-value store
   */
  public keyValue?: TealKeyValue[];

  /**
   * last proposed round
   */
  public lastProposed?: number;

  /**
   * participation keys
   */
  public participation?: AccountParticipation;

  /**
   * a pending transaction
   */
  public pending?: SignedTransaction;

  /**
   * delegation status
   */
  public status?: string;

  /**
   * Creates a new `Account` object.
   * @param address - the account public key
   * @param amount - (algo) total number of MicroAlgos in the account
   * @param txnId - a transaction id
   * @param args - byte arguments
   * @param assets - assets held
   * @param authAddr - the address against which signing should be checked
   * @param keyValue - a key-value store
   * @param lastProposed - last proposed round
   * @param participation - participation keys
   * @param pending - a pending transaction
   * @param status - delegation status
   */
  constructor({
    address,
    amount,
    txnId,
    args,
    assets,
    authAddr,
    keyValue,
    lastProposed,
    participation,
    pending,
    status,
  }: {
    address: string
    amount: (number | bigint)
    txnId: string
    args?: Uint8Array[]
    assets?: AssetHolding[]
    authAddr?: (Address | string)
    keyValue?: TealKeyValue[]
    lastProposed?: (number | bigint)
    participation?: AccountParticipation
    pending?: SignedTransaction
    status?: string
  }) {
    this.address = address;
    this.amount = ensureBigInt(amount);
    this.txnId = txnId;
    this.args = args;
    this.assets = assets;
    this.authAddr = typeof authAddr === 'string' ? Address.fromString(authAddr) : authAddr;
    this.keyValue = keyValue;
    this.lastProposed = typeof lastProposed === 'undefined' ? undefined : ensureSafeInteger(lastProposed);
    this.participation = participation;
    this.pending = pending;
    this.status = status;
  }

  // eslint-disable-next-line class-methods-use-this
  getEncodingSchema(): Schema {
    return Account.encodingSchema;
  }

  toEncodingData(): Map<string, unknown> {
    return new Map<string, unknown>([
    ['address', this.address],
    ['amount', this.amount],
    ['txn-id', this.txnId],
    ['args', this.args],
    ['assets', typeof this.assets !== "undefined" ? this.assets.map(v => v.toEncodingData()) : undefined],
    ['auth-addr', typeof this.authAddr !== "undefined" ? this.authAddr.toString() : undefined],
    ['key-value', typeof this.keyValue !== "undefined" ? this.keyValue.map(v => v.toEncodingData()) : undefined],
    ['last-proposed', this.lastProposed],
    ['participation', typeof this.participation !== "undefined" ? this.participation.toEncodingData() : undefined],
    ['pending', typeof this.pending !== "undefined" ? this.pending.toEncodingData() : undefined],
    ['status', this.status],
    ]);
  }

  static fromEncodingData(data: unknown): Account {
    if (!(data instanceof Map)) {
      throw new Error(`Invalid decoded Account: ${data}`);
    }
    return new Account({
      address: data.get('address'),
      amount: data.get('amount'),
      txnId: data.get('txn-id'),
      args: data.get('args'),
      assets: typeof data.get('assets') !== "undefined" ? data.get('assets').map((v: unknown) => AssetHolding.fromEncodingData(v)) : undefined,
      authAddr: data.get('auth-addr'),
      keyValue: typeof data.get('key-value') !== "undefined" ? data.get('key-value').map((v: unknown) => TealKeyValue.fromEncodingData(v)) : undefined,
      lastProposed: data.get('last-proposed'),
      participation: typeof data.get('participation') !== "undefined" ? AccountParticipation.fromEncodingData(data.get('participation')) : undefined,
      pending: typeof data.get('pending') !== "undefined" ? SignedTransaction.fromEncodingData(data.get('pending')) : undefined,
      status: data.get('status'),
    });
  }
}

export class AccountParticipation implements Encodable {

  private static encodingSchemaValue: Schema | undefined;

  static get encodingSchema(): Schema {
    if (!this.encodingSchemaValue) {
      this.encodingSchemaValue = new NamedMapSchema([]);
      (this.encodingSchemaValue as NamedMapSchema).pushEntries(
        { key: 'vote-key', valueSchema: new ByteArraySchema(), omitEmpty: true },
      );
    }
    return this.encodingSchemaValue;
  }

  /**
   * root participation public key
   */
  public voteKey: Uint8Array;

  /**
   * Creates a new `AccountParticipation` object.
   * @param voteKey - root participation public key
   */
  constructor({
    voteKey,
  }: {
    voteKey: string | Uint8Array
  }) {
    this.voteKey = typeof voteKey === 'string' ? base64ToBytes(voteKey) : voteKey;
  }

  // eslint-disable-next-line class-methods-use-this
  getEncodingSchema(): Schema {
    return AccountParticipation.encodingSchema;
  }

  toEncodingData(): Map<string, unknown> {
    return new Map<string, unknown>([
    ['vote-key', this.voteKey],
    ]);
  }

  static fromEncodingData(data: unknown): AccountParticipation {
    if (!(data instanceof Map)) {
      throw new Error(`Invalid decoded AccountParticipation: ${data}`);
    }
    return new AccountParticipation({
      voteKey: data.get('vote-key'),
    });
  }
}

export class AssetHolding implements Encodable {

  private static encodingSchemaValue: Schema | undefined;

  static get encodingSchema(): Schema {
    if (!this.encodingSchemaValue) {
      this.encodingSchemaValue = new NamedMapSchema([]);
      (this.encodingSchemaValue as NamedMapSchema).pushEntries(
        { key: 'amount', valueSchema: new Uint64Schema(), omitEmpty: true },
        { key: 'asset-id', valueSchema: new Uint64Schema(), omitEmpty: true },
      );
    }
    return this.encodingSchemaValue;
  }

  /**
   * number of units held
   */
  public amount: number;

  /**
   * asset ID of the holding
   */
  public assetId: bigint;

  /**
   * Creates a new `AssetHolding` object.
   * @param amount - number of units held
   * @param assetId - asset ID of the holding
   */
  constructor({
    amount,
    assetId,
  }: {
    amount: (number | bigint)
    assetId: (number | bigint)
  }) {
    this.amount = ensureSafeInteger(amount);
    this.assetId = ensureBigInt(assetId);
  }

  // eslint-disable-next-line class-methods-use-this
  getEncodingSchema(): Schema {
    return AssetHolding.encodingSchema;
  }

  toEncodingData(): Map<string, unknown> {
    return new Map<string, unknown>([
    ['amount', this.amount],
    ['asset-id', this.assetId],
    ]);
  }

  static fromEncodingData(data: unknown): AssetHolding {
    if (!(data instanceof Map)) {
      throw new Error(`Invalid decoded AssetHolding: ${data}`);
    }
    return new AssetHolding({
      amount: data.get('amount'),
      assetId: data.get('asset-id'),
    });
  }
}

/**
 * A potentially truncated list of transactions.
 */
export class PendingTransactionsResponse implements Encodable {

  private static encodingSchemaValue: Schema | undefined;

  static get encodingSchema(): Schema {
    if (!this.encodingSchemaValue) {
      this.encodingSchemaValue = new NamedMapSchema([]);
      (this.encodingSchemaValue as NamedMapSchema).pushEntries(
        { key: 'top-transactions', valueSchema: new ArraySchema(SignedTransaction.encodingSchema), omitEmpty: true },
        { key: 'total-transactions', valueSchema: new Uint64Schema(), omitEmpty: true },
      );
    }
    return this.encodingSchemaValue;
  }

  /**
   * an array of signed transaction objects
   */
  public topTransactions: SignedTransaction[];

  /**
   * total number of transactions in the pool
   */
  public totalTransactions: number;

  /**
   * Creates a new `PendingTransactionsResponse` object.
   * @param topTransactions - an array of signed transaction objects
   * @param totalTransactions - total number of transactions in the pool
   */
  constructor({
    topTransactions,
    totalTransactions,
  }: {
    topTransactions: SignedTransaction[]
    totalTransactions: (number | bigint)
  }) {
    this.topTransactions = topTransactions;
    this.totalTransactions = ensureSafeInteger(totalTransactions);
  }

  // eslint-disable-next-line class-methods-use-this
  getEncodingSchema(): Schema {
    return PendingTransactionsResponse.encodingSchema;
  }

  toEncodingData(): Map<string, unknown> {
    return new Map<string, unknown>([
    ['top-transactions', this.topTransactions.map(v => v.toEncodingData())],
    ['total-transactions', this.totalTransactions],
    ]);
  }

  static fromEncodingData(data: unknown): PendingTransactionsResponse {
    if (!(data instanceof Map)) {
      throw new Error(`Invalid decoded PendingTransactionsResponse: ${data}`);
    }
    return new PendingTransactionsResponse({
      topTransactions: (data.get('top-transactions') ?? []).map((v: unknown) => SignedTransaction.fromEncodingData(v)),
      totalTransactions: data.get('total-transactions'),
    });
  }
}

export class TealKeyValue implements Encodable {

  private static encodingSchemaValue: Schema | undefined;

  static get encodingSchema(): Schema {
    if (!this.encodingSchemaValue) {
      this.encodingSchemaValue = new NamedMapSchema([]);
      (this.encodingSchemaValue as NamedMapSchema).pushEntries(
        { key: 'key', valueSchema: new ByteArraySchema(), omitEmpty: true },
      );
    }
    return this.encodingSchemaValue;
  }

  public key: Uint8Array;

  /**
   * Creates a new `TealKeyValue` object.
   * @param key - 
   */
  constructor({
    key,
  }: {
    key: string | Uint8Array
  }) {
    this.key = typeof key === 'string' ? base64ToBytes(key) : key;
  }

  // eslint-disable-next-line class-methods-use-this
  getEncodingSchema(): Schema {
    return TealKeyValue.encodingSchema;
  }

  toEncodingData(): Map<string, unknown> {
    return new Map<string, unknown>([
    ['key', this.key],
    ]);
  }

  static fromEncodingData(data: unknown): TealKeyValue {
    if (!(data instanceof Map)) {
      throw new Error(`Invalid decoded TealKeyValue: ${data}`);
    }
    return new TealKeyValue({
      key: data.get('key'),
    });
  }
}

