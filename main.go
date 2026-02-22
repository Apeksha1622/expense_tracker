package main

import "github.com/gin-gonic/gin"

func main() {
	InitDB()

	r := gin.Default()

	// ===== PROFESSIONAL HOMEPAGE =====
	r.GET("/", func(c *gin.Context) {
		c.Data(200, "text/html; charset=utf-8", []byte(`
<!DOCTYPE html>
<html>
<head>
<title>Expense Tracker API</title>

<style>
body {
	font-family: Arial, sans-serif;
	background: #f4f6f8;
	margin: 0;
	padding: 40px;
}

.container {
	max-width: 850px;
	margin: auto;
	background: white;
	padding: 30px;
	border-radius: 10px;
	box-shadow: 0 4px 12px rgba(0,0,0,0.1);
}

h1 {
	color: #2c3e50;
	margin-top: 0;
}

.status {
	color: green;
	font-weight: bold;
}

.endpoint {
	background: #eef2f7;
	padding: 12px;
	margin: 8px 0;
	border-radius: 6px;
	font-family: monospace;
}

.footer {
	margin-top: 20px;
	color: #777;
	font-size: 14px;
}
</style>
</head>

<body>
<div class="container">

<h1>Expense Tracker & Debt Settlement API</h1>

<p>
This backend service manages shared expenses among groups and computes
optimal settlements using a greedy algorithm.
</p>

<p class="status">✔ Server is running successfully</p>

<h3>Available API Endpoints</h3>

<div class="endpoint">POST /users — Create user</div>
<div class="endpoint">POST /groups — Create group</div>
<div class="endpoint">POST /groups/{id}/add — Add user to group</div>
<div class="endpoint">POST /expenses — Add shared expense</div>
<div class="endpoint">GET /settlement/{groupId} — Calculate settlements</div>

<div class="footer">
Built with Go, Gin, GORM, and SQLite
</div>

</div>
</body>
</html>
`))
	})

	// ===== API ROUTES =====
	r.POST("/users", CreateUser)
	r.POST("/groups", CreateGroup)
	r.POST("/groups/:id/add", AddUserToGroup)
	r.POST("/expenses", AddExpense)
	r.GET("/settlement/:groupId", GetSettlement)

	r.Run(":8080")
}
