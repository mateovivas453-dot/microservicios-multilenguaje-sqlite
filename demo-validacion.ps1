$ErrorActionPreference = "Stop"

Write-Host "=== 1. Estado de los contenedores Docker ===" -ForegroundColor Cyan
docker compose ps

Write-Host "`n=== 2. Verificando endpoints de salud (/health y /auth/status) ===" -ForegroundColor Cyan
Invoke-RestMethod -Uri "http://localhost:8000/health" | ConvertTo-Json -Compress
Invoke-RestMethod -Uri "http://localhost:8001/auth/status" | ConvertTo-Json -Compress
Invoke-RestMethod -Uri "http://localhost:8002/health" | ConvertTo-Json -Compress
Invoke-RestMethod -Uri "http://localhost:8003/health" | ConvertTo-Json -Compress

Write-Host "`n=== 3. Probando Users API (Python :8000) ===" -ForegroundColor Green
$u1 = Invoke-RestMethod -Method Post -Uri "http://localhost:8000/users" -ContentType "application/json" -Body '{"name":"Ana Torres","email":"ana.demo@ejemplo.com","password":"password123"}'
Write-Host "Creado usuario ID $($u1.user.id): $($u1.user.name)"
$uUpd = Invoke-RestMethod -Method Put -Uri "http://localhost:8000/users/$($u1.user.id)" -ContentType "application/json" -Body '{"name":"Ana Torres Editada"}'
Write-Host "Actualizado usuario: $($uUpd.user.name)"

Write-Host "`n=== 4. Probando Auth API (Java :8001) ===" -ForegroundColor Green
$loginOk = Invoke-RestMethod -Method Post -Uri "http://localhost:8001/auth/login" -ContentType "application/json" -Body '{"username":"admin@ejemplo.com","password":"admin123"}'
Write-Host "Login válido -> valid=$($loginOk.valid), token=$($loginOk.token)"
try {
    Invoke-RestMethod -Method Post -Uri "http://localhost:8001/auth/login" -ContentType "application/json" -Body '{"username":"admin@ejemplo.com","password":"mal"}'
} catch {
    Write-Host "Login inválido -> HTTP $([int]$_.Exception.Response.StatusCode) rechazado correctamente"
}

Write-Host "`n=== 5. Probando Orders API (Go :8002) ===" -ForegroundColor Green
$o1 = Invoke-RestMethod -Method Post -Uri "http://localhost:8002/orders" -ContentType "application/json" -Body '{"customer_name":"Ana Torres","product_name":"Monitor 4K","quantity":2,"total_price":650.50,"status":"pendiente","notes":"Fragil"}'
Write-Host "Creado pedido ID $($o1.order.id) con estado: $($o1.order.status)"
$oUpd = Invoke-RestMethod -Method Patch -Uri "http://localhost:8002/orders/$($o1.order.id)/status" -ContentType "application/json" -Body '{"status":"enviado"}'
Write-Host "Actualizado estado pedido ID $($oUpd.order.id): $($oUpd.order.status)"

Write-Host "`n=== 6. Probando Products API (JavaScript :8003) ===" -ForegroundColor Green
$p1 = Invoke-RestMethod -Method Post -Uri "http://localhost:8003/products" -ContentType "application/json" -Body '{"name":"Monitor 4K","description":"IPS 27 pulgadas","price":325.25,"stock":20}'
Write-Host "Creado producto ID $($p1.product.id): $($p1.product.name) (stock=$($p1.product.stock))"
$pUpd = Invoke-RestMethod -Method Put -Uri "http://localhost:8003/products/$($p1.product.id)" -ContentType "application/json" -Body '{"stock":18}'
Write-Host "Actualizado stock producto ID $($pUpd.product.id): stock=$($pUpd.product.stock)"

Write-Host "`n=== 7. Probando PERSISTENCIA (docker compose down -> docker compose up -d) ===" -ForegroundColor Yellow
docker compose down
docker compose up -d
Start-Sleep -Seconds 5

Write-Host "`n=== 8. Consultando datos tras recrear contenedores ===" -ForegroundColor Cyan
Write-Host "Usuarios persistidos: $((Invoke-RestMethod -Uri 'http://localhost:8000/users').count)"
Write-Host "Intentos de login persistidos: $((Invoke-RestMethod -Uri 'http://localhost:8001/auth/logs').count)"
Write-Host "Pedidos persistidos: $((Invoke-RestMethod -Uri 'http://localhost:8002/orders').count)"
Write-Host "Productos persistidos: $((Invoke-RestMethod -Uri 'http://localhost:8003/products').count)"
