package ch.bziswiler

import ch.bziswiler.pvlogger.shared.rest.AveragePowerDto
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_API_V1_PATH
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_READ_AVERAGE_POWER_PATH
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_READ_DATA_TODAY_VALUES_PATH
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_READ_LATEST_KPI_PATH
import ch.bziswiler.pvlogger.shared.rest.KpiValuesDto
import ch.bziswiler.testutils.TestBase
import ch.bziswiler.testutils.TestDataFactory.cleanAllTables
import ch.bziswiler.testutils.TestDataFactory.seedKpiRow
import io.ktor.client.request.get
import io.ktor.client.statement.bodyAsText
import io.ktor.http.HttpStatusCode.Companion.BadRequest
import io.ktor.http.HttpStatusCode.Companion.NotFound
import io.ktor.http.HttpStatusCode.Companion.OK
import kotlinx.serialization.json.Json
import org.junit.jupiter.api.Assertions.assertEquals
import org.junit.jupiter.api.Assertions.assertTrue
import org.junit.jupiter.api.Test
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset

class HouseKpiControllerTest : TestBase() {

    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun `today KPIs empty DB returns empty list`() = withApp {
        startApplication()
        cleanAllTables()
        val response = client.get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_DATA_TODAY_VALUES_PATH")
        assertEquals(OK, response.status)
        val kpis = json.decodeFromString<List<KpiValuesDto>>(response.bodyAsText())
        assertTrue(kpis.isEmpty())
    }

    @Test
    fun `today KPIs filters by date`() = withApp {
        startApplication()
        cleanAllTables()
        val now = Instant.now()
        seedKpiRow(dateCreated = now.minusSeconds(86400), solarPower = 1.0)
        seedKpiRow(dateCreated = now, solarPower = 2.0)
        val kpis = json.decodeFromString<List<KpiValuesDto>>(
            client.get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_DATA_TODAY_VALUES_PATH").bodyAsText()
        )
        assertEquals(1, kpis.size)
        assertEquals(2.0, kpis[0].solarPower)
    }

    @Test
    fun `KPIs for specific date`() = withApp {
        startApplication()
        cleanAllTables()
        seedKpiRow(dateCreated = LocalDate.of(2025, 6, 15).atTime(10, 0).toInstant(ZoneOffset.UTC), solarPower = 3.5)
        seedKpiRow(dateCreated = LocalDate.of(2025, 6, 15).atTime(12, 0).toInstant(ZoneOffset.UTC), solarPower = 4.5)
        seedKpiRow(dateCreated = LocalDate.of(2025, 6, 16).atTime(10, 0).toInstant(ZoneOffset.UTC), solarPower = 9.0)
        val kpis = json.decodeFromString<List<KpiValuesDto>>(
            client.get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_DATA_TODAY_VALUES_PATH/2025-6-15").bodyAsText()
        )
        assertEquals(2, kpis.size)
        assertEquals(3.5, kpis[0].solarPower)
        assertEquals(4.5, kpis[1].solarPower)
    }

    @Test
    fun `invalid date returns 400`() = withApp {
        startApplication()
        cleanAllTables()
        val response = client.get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_DATA_TODAY_VALUES_PATH/not-a-date")
        assertEquals(BadRequest, response.status)
        assertEquals("Invalid date format", response.bodyAsText())
    }

    @Test
    fun `latest KPI returns newest`() = withApp {
        startApplication()
        cleanAllTables()
        val now = Instant.now()
        seedKpiRow(dateCreated = now.minusSeconds(3600), solarPower = 1.0)
        seedKpiRow(dateCreated = now, solarPower = 5.0)
        val kpi = json.decodeFromString<KpiValuesDto>(
            client.get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_LATEST_KPI_PATH").bodyAsText()
        )
        assertEquals(5.0, kpi.solarPower)
    }

    @Test
    fun `latest KPI returns 404 when empty`() = withApp {
        startApplication()
        cleanAllTables()
        val response = client.get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_LATEST_KPI_PATH")
        assertEquals(NotFound, response.status)
    }

    @Test
    fun `gridPower is gridToHouse minus solarToGrid`() = withApp {
        startApplication()
        cleanAllTables()
        seedKpiRow(
            dateCreated = Instant.now(),
            gridToHousePower = 3.456,
            solarToGridPower = 1.234,
        )
        val kpi = json.decodeFromString<KpiValuesDto>(
            client.get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_LATEST_KPI_PATH").bodyAsText()
        )
        assertEquals(2.22, kpi.gridPower)
        assertEquals(3.46, kpi.gridToHousePower)
        assertEquals(1.23, kpi.solarToGridPower)
    }

    private val averagePath = "/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_AVERAGE_POWER_PATH"

    @Test
    fun `average power is the mean of the rows in the window, end inclusive`() = withApp {
        startApplication()
        cleanAllTables()
        val until = Instant.parse("2026-06-15T10:05:03Z")
        seedKpiRow(dateCreated = until.minusSeconds(300), solarPower = 100.0) // window start: excluded
        seedKpiRow(dateCreated = until.minusSeconds(240), solarPower = 1.0, solarToGridPower = 0.5,
            gridToHousePower = 0.0, ownConsumption = 0.4)
        seedKpiRow(dateCreated = until.minusSeconds(120), solarPower = 2.0, solarToGridPower = 1.0,
            gridToHousePower = 0.3, ownConsumption = 0.6)
        seedKpiRow(dateCreated = until, solarPower = 3.0, solarToGridPower = 1.5,
            gridToHousePower = 0.6, ownConsumption = 0.8)
        seedKpiRow(dateCreated = until.plusSeconds(60), solarPower = 100.0) // after until: excluded
        val response = client.get("$averagePath?until=${until.toEpochMilli()}&minutes=5")
        assertEquals(OK, response.status)
        val average = json.decodeFromString<AveragePowerDto>(response.bodyAsText())
        assertEquals(3, average.samples)
        assertEquals(until.minusSeconds(300).toEpochMilli(), average.from)
        assertEquals(until.toEpochMilli(), average.until)
        assertEquals(2.0, average.solarPower, 1e-9)
        assertEquals(1.0, average.solarToGridPower, 1e-9)
        assertEquals(0.3, average.gridToHousePower, 1e-9)
        assertEquals(0.6, average.ownConsumption, 1e-9)
    }

    @Test
    fun `average power defaults to five minutes`() = withApp {
        startApplication()
        cleanAllTables()
        val until = Instant.parse("2026-06-15T10:05:03Z")
        seedKpiRow(dateCreated = until.minusSeconds(360), solarPower = 100.0)
        seedKpiRow(dateCreated = until, solarPower = 2.0)
        val average = json.decodeFromString<AveragePowerDto>(
            client.get("$averagePath?until=${until.toEpochMilli()}").bodyAsText()
        )
        assertEquals(1, average.samples)
        assertEquals(2.0, average.solarPower, 1e-9)
    }

    @Test
    fun `average power returns 404 when the window is empty`() = withApp {
        startApplication()
        cleanAllTables()
        seedKpiRow(dateCreated = Instant.parse("2026-06-15T09:00:00Z"), solarPower = 1.0)
        val response = client.get("$averagePath?until=${Instant.parse("2026-06-15T10:00:00Z").toEpochMilli()}")
        assertEquals(NotFound, response.status)
    }

    @Test
    fun `average power rejects a missing until and minutes out of range`() = withApp {
        startApplication()
        cleanAllTables()
        assertEquals(BadRequest, client.get(averagePath).status)
        assertEquals(BadRequest, client.get("$averagePath?until=abc").status)
        assertEquals(BadRequest, client.get("$averagePath?until=1&minutes=0").status)
        assertEquals(BadRequest, client.get("$averagePath?until=1&minutes=61").status)
        assertEquals(BadRequest, client.get("$averagePath?until=1&minutes=x").status)
    }
}
