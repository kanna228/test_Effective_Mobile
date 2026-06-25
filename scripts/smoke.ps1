param(
    [string]$BaseUrl = $(if ($env:API_BASE_URL) { $env:API_BASE_URL } else { "http://localhost:8080" }),
    [string]$SwaggerUrl = $(if ($env:SWAGGER_URL) { $env:SWAGGER_URL } else { "http://localhost:8081/swagger.yaml" })
)

$ErrorActionPreference = "Stop"

$createdId = $null
$checks = New-Object System.Collections.Generic.List[object]

function Add-Check {
    param(
        [string]$Name,
        [string]$Details
    )

    $checks.Add([PSCustomObject]@{
        Check = $Name
        Status = "PASS"
        Details = $Details
    })
}

function Invoke-Json {
    param(
        [string]$Method,
        [string]$Uri,
        [object]$Body = $null
    )

    $params = @{
        Method = $Method
        Uri = $Uri
        TimeoutSec = 15
    }

    if ($null -ne $Body) {
        $params.ContentType = "application/json"
        $params.Body = ($Body | ConvertTo-Json)
    }

    return Invoke-RestMethod @params
}

function Assert-Equal {
    param(
        [object]$Actual,
        [object]$Expected,
        [string]$Message
    )

    if ($Actual -ne $Expected) {
        throw "$Message. Expected '$Expected', got '$Actual'"
    }
}

try {
    Write-Host "Running API smoke test against $BaseUrl"

    $health = Invoke-Json -Method Get -Uri "$BaseUrl/health"
    Assert-Equal -Actual $health.status -Expected "ok" -Message "Health check failed"
    Add-Check -Name "GET /health" -Details "status=ok"

    $healthz = Invoke-Json -Method Get -Uri "$BaseUrl/healthz"
    Assert-Equal -Actual $healthz.status -Expected "ok" -Message "Healthz check failed"
    Add-Check -Name "GET /healthz" -Details "status=ok"

    $swagger = Invoke-WebRequest -UseBasicParsing -Uri $SwaggerUrl -TimeoutSec 15
    Assert-Equal -Actual $swagger.StatusCode -Expected 200 -Message "Swagger document failed"
    Add-Check -Name "GET /swagger.yaml" -Details "status=200"

    $userId = ([guid]::NewGuid()).ToString()
    $serviceName = "Smoke Test " + ([guid]::NewGuid().ToString("N").Substring(0, 8))

    $createBody = @{
        service_name = $serviceName
        price = 400
        user_id = $userId
        start_date = "07-2025"
    }

    $created = Invoke-Json -Method Post -Uri "$BaseUrl/api/v1/subscriptions" -Body $createBody
    $createdId = $created.id
    if ([string]::IsNullOrWhiteSpace($createdId)) {
        throw "Create subscription did not return id"
    }
    Assert-Equal -Actual $created.service_name -Expected $serviceName -Message "Created service_name mismatch"
    Assert-Equal -Actual $created.price -Expected 400 -Message "Created price mismatch"
    Assert-Equal -Actual $created.user_id -Expected $userId -Message "Created user_id mismatch"
    Assert-Equal -Actual $created.start_date -Expected "07-2025" -Message "Created start_date mismatch"
    Add-Check -Name "POST /api/v1/subscriptions" -Details "id=$createdId"

    $list = Invoke-Json -Method Get -Uri "$BaseUrl/api/v1/subscriptions?user_id=$userId&service_name=$([uri]::EscapeDataString($serviceName))"
    $listed = @($list.items | Where-Object { $_.id -eq $createdId })
    Assert-Equal -Actual $listed.Count -Expected 1 -Message "Created subscription was not found in list"
    Add-Check -Name "GET /api/v1/subscriptions" -Details "created item found"

    $fetched = Invoke-Json -Method Get -Uri "$BaseUrl/api/v1/subscriptions/$createdId"
    Assert-Equal -Actual $fetched.id -Expected $createdId -Message "Fetched id mismatch"
    Assert-Equal -Actual $fetched.service_name -Expected $serviceName -Message "Fetched service_name mismatch"
    Add-Check -Name "GET /api/v1/subscriptions/{id}" -Details "item fetched"

    $sum = Invoke-Json -Method Get -Uri "$BaseUrl/api/v1/subscriptions/sum?period_from=07-2025&period_to=12-2025&user_id=$userId&service_name=$([uri]::EscapeDataString($serviceName))"
    Assert-Equal -Actual $sum.total -Expected 2400 -Message "Initial sum mismatch"
    Add-Check -Name "GET /api/v1/subscriptions/sum" -Details "400 rub x 6 months = 2400"

    $updateBody = @{
        service_name = $serviceName
        price = 500
        user_id = $userId
        start_date = "07-2025"
        end_date = "08-2025"
    }

    $updated = Invoke-Json -Method Put -Uri "$BaseUrl/api/v1/subscriptions/$createdId" -Body $updateBody
    Assert-Equal -Actual $updated.price -Expected 500 -Message "Updated price mismatch"
    Assert-Equal -Actual $updated.end_date -Expected "08-2025" -Message "Updated end_date mismatch"
    Add-Check -Name "PUT /api/v1/subscriptions/{id}" -Details "price=500, end_date=08-2025"

    $updatedSum = Invoke-Json -Method Get -Uri "$BaseUrl/api/v1/subscriptions/sum?period_from=07-2025&period_to=12-2025&user_id=$userId&service_name=$([uri]::EscapeDataString($serviceName))"
    Assert-Equal -Actual $updatedSum.total -Expected 1000 -Message "Updated sum mismatch"
    Add-Check -Name "GET /api/v1/subscriptions/sum after update" -Details "500 rub x 2 months = 1000"

    Invoke-Json -Method Delete -Uri "$BaseUrl/api/v1/subscriptions/$createdId" | Out-Null
    Add-Check -Name "DELETE /api/v1/subscriptions/{id}" -Details "deleted id=$createdId"
    $createdId = $null

    try {
        Invoke-Json -Method Get -Uri "$BaseUrl/api/v1/subscriptions/$($updated.id)" | Out-Null
        throw "Deleted subscription is still available"
    } catch {
        if ($_.Exception.Response.StatusCode.value__ -ne 404) {
            throw
        }
    }
    Add-Check -Name "GET deleted subscription" -Details "status=404"

    $checks | Format-Table -AutoSize
    Write-Host "Smoke test passed."
} catch {
    Write-Error $_
    exit 1
} finally {
    if (-not [string]::IsNullOrWhiteSpace($createdId)) {
        try {
            Invoke-Json -Method Delete -Uri "$BaseUrl/api/v1/subscriptions/$createdId" | Out-Null
            Write-Host "Cleaned up subscription $createdId"
        } catch {
            Write-Warning "Cleanup failed for subscription $createdId"
        }
    }
}
