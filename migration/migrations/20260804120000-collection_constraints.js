const customersColl = "customers";
const branchsColl = "branchs";
const loansColl = "loans";
const transactionsColl = "transactions";

function log(message) {
    console.log(`[${new Date().toISOString()}] ${message}`);
}

module.exports = {
    /**
     * @param db {import('mongodb').Db}
     * @param client {import('mongodb').MongoClient}
     * @returns {Promise<void>}
     */
    async up(db, client) {
        try {
            await db.command({
                collMod: customersColl,
                validator: {
                    $jsonSchema: {
                        bsonType: "object",
                        required: ["customer_id", "first_name", "last_name", "email", "phone"],
                        properties: {
                            customer_id: { bsonType: "string", description: "must be a string and is required" },
                            first_name: { bsonType: "string", description: "must be a string and is required" },
                            last_name: { bsonType: "string", description: "must be a string and is required" },
                            email: { bsonType: "string", description: "must be a string and is required" },
                            phone: { bsonType: "string", description: "must be a string and is required" },
                            city: { bsonType: "string" },
                            dob: { bsonType: "string" },
                            created_at: { bsonType: "date" },
                            updated_at: { bsonType: "date" },
                            accounts: {
                                bsonType: "array",
                                items: {
                                    bsonType: "object",
                                    required: ["account_id", "balance", "pin_code", "status", "type"],
                                    properties: {
                                        account_id: { bsonType: "string" },
                                        balance: { bsonType: "int" },
                                        pin_code: { bsonType: "string" },
                                        status: { enum: [-2, -1, 0, 1] },
                                        type: { enum: [0, 1] },
                                        created_at: { bsonType: "date" },
                                        updated_at: { bsonType: "date" },
                                    }
                                }
                            }
                        }
                    }
                }
            });
            log(`Validator applied on ${customersColl}.`);

            await db.command({
                collMod: branchsColl,
                validator: {
                    $jsonSchema: {
                        bsonType: "object",
                        required: ["branch_id", "branch_name", "branch_location"],
                        properties: {
                            branch_id: { bsonType: "string", description: "must be a string and is required" },
                            branch_name: { bsonType: "string", description: "must be a string and is required" },
                            branch_location: { bsonType: "string", description: "must be a string and is required" },
                            created_at: { bsonType: "date" },
                            updated_at: { bsonType: "date" },
                        }
                    }
                }
            });
            log(`Validator applied on ${branchsColl}.`);

            await db.command({
                collMod: loansColl,
                validator: {
                    $jsonSchema: {
                        bsonType: "object",
                        required: ["loan_id", "customer_id", "loan_amount", "loan_type", "date_issued"],
                        properties: {
                            loan_id: { bsonType: "string", description: "must be a string and is required" },
                            customer_id: { bsonType: "string", description: "must be a string and is required" },
                            loan_amount: { bsonType: ["double", "int", "long"], description: "must be a number and is required" },
                            loan_type: { enum: [1, 2, 3], description: "1=personal, 2=mortgage, 3=auto" },
                            date_issued: { bsonType: "date" },
                            created_at: { bsonType: "date" },
                            updated_at: { bsonType: "date" },
                        }
                    }
                }
            });
            log(`Validator applied on ${loansColl}.`);

            await db.command({
                collMod: transactionsColl,
                validator: {
                    $jsonSchema: {
                        bsonType: "object",
                        required: ["transaction_id", "from_account_id", "to_account_id", "action", "amount", "date_issued"],
                        properties: {
                            transaction_id: { bsonType: "string", description: "must be a string and is required" },
                            from_account_id: { bsonType: "string", description: "must be a string and is required" },
                            to_account_id: { bsonType: "string", description: "must be a string and is required" },
                            action: { bsonType: "string", description: "must be a string and is required" },
                            amount: { bsonType: "int", description: "must be an int and is required" },
                            balance_change: { bsonType: "int" },
                            date_issued: { bsonType: "date" },
                            created_at: { bsonType: "string" },
                            updated_at: { bsonType: "string" },
                        }
                    }
                }
            });
            log(`Validator applied on ${transactionsColl}.`);

        } catch (error) {
            log(`error applying validators: ${error.message}`);
            throw error;
        }
    },

    /**
     * @param db {import('mongodb').Db}
     * @param client {import('mongodb').MongoClient}
     * @returns {Promise<void>}
     */
    async down(db, client) {
        try {
            await db.command({ collMod: customersColl, validator: {} });
            await db.command({ collMod: branchsColl, validator: {} });
            await db.command({ collMod: loansColl, validator: {} });
            await db.command({ collMod: transactionsColl, validator: {} });
            log(`Validators removed on all collections.`);
        } catch (error) {
            log(`error removing validators: ${error.message}`);
            throw error;
        }
    }
};
