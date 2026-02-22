Expense Tracker & Bill Splitting API
Overview

A REST API to manage shared expenses among friends, roommates, or teams. Easily track group spending, split bills, and calculate optimized debt settlements.

Key Features

Create and manage users and groups

Add shared expenses

Equal bill splitting

Compute minimal transactions to settle debts

Persistent storage using SQLite

RESTful API design

Tech Stack

Go (Golang)

Gin Web Framework

GORM ORM

SQLite Database

API Endpoints
Users

POST /users — Create a new user

Groups

POST /groups — Create a group

POST /groups/{id}/add — Add a user to a group

Expenses

POST /expenses — Add a shared expense

Settlement

GET /settlement/{groupId} — Calculate optimal settlements

Settlement Algorithm

Net balances are calculated for each user. Creditors and debtors are matched using a greedy approach to minimize the number of transactions.

Time Complexity: O(n log n)

How to Run
go mod tidy
go run .