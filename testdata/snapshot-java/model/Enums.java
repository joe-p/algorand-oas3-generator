package com.algorand.algosdk.v2.client.model;

import com.fasterxml.jackson.annotation.JsonCreator;
import com.fasterxml.jackson.annotation.JsonProperty;

public class Enums {

    /**
     * Exclude additional items.
     */
    public enum Exclude {
        @JsonProperty("all") ALL("all"),
        @JsonProperty("none") NONE("none"),
        @JsonProperty("") UNKNOWN("");

        final String serializedName;
        Exclude(String name) {
            this.serializedName = name;
        }

        @Override
        public String toString() {
            return this.serializedName;
        }

        @JsonCreator
        public static Exclude forValue(String value) {
            for (Exclude t : values()) {
                if (t.serializedName.equalsIgnoreCase(value)) {
                    return t;
                }
            }
            return UNKNOWN;
        }

    }

    /**
     * delegation status
     */
    public enum Status {
        @JsonProperty("Offline") OFFLINE("Offline"),
        @JsonProperty("Online") ONLINE("Online"),
        @JsonProperty("") UNKNOWN("");

        final String serializedName;
        Status(String name) {
            this.serializedName = name;
        }

        @Override
        public String toString() {
            return this.serializedName;
        }

        @JsonCreator
        public static Status forValue(String value) {
            for (Status t : values()) {
                if (t.serializedName.equalsIgnoreCase(value)) {
                    return t;
                }
            }
            return UNKNOWN;
        }

    }

}
