// This file is part of Ark Go Client.
//
// (c) Ark Ecosystem <info@ark.io>
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package client

type CreateTransactionRequest struct {
	// Signed transactions, sent to the node as they marshal to JSON, such as a *crypto.Transaction from go-crypto
	Transactions []interface{} `json:"transactions,omitempty"`
}
