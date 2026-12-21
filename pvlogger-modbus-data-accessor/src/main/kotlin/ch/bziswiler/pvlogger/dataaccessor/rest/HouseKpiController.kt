package ch.bziswiler.pvlogger.dataaccessor.rest

import ch.bziswiler.pvlogger.dataaccessor.database.access.HousePowerKpiDao
import ch.bziswiler.pvlogger.dataaccessor.rest.DataAccessorParameterNames.DATE
import ch.bziswiler.pvlogger.dataaccessor.rest.DataAccessorParameterNames.MINUTES
import ch.bziswiler.pvlogger.dataaccessor.rest.DataAccessorParameterNames.UNTIL
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_API_V1_PATH
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_READ_AVERAGE_POWER_PATH
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_READ_DATA_TODAY_VALUES_PATH
import ch.bziswiler.pvlogger.shared.rest.DataAccessorPaths.DATA_ACCESSOR_READ_LATEST_KPI_PATH
import io.ktor.http.HttpStatusCode.Companion.BadRequest
import io.ktor.http.HttpStatusCode.Companion.NotFound
import io.ktor.http.HttpStatusCode.Companion.OK
import io.ktor.server.response.respond
import io.ktor.server.response.respondText
import io.ktor.server.routing.Route
import io.ktor.server.routing.get
import io.ktor.server.routing.route
import java.time.Instant
import java.time.LocalDate
import java.time.format.DateTimeFormatter.ofPattern

private const val DATE_PATTERN = "yyyy-M-d"
private const val DEFAULT_AVERAGE_MINUTES = 5L
private val AVERAGE_MINUTES_RANGE = 1L..60L

fun Route.readHouseKpiValues() {
    route("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_DATA_TODAY_VALUES_PATH") {
        get { call.respond(OK, HousePowerKpiDao.todaysKpis()) }
        get("/{$DATE}") {
            call.parameters[DATE]?.let { date ->
                HousePowerKpiDao.kpisOf(LocalDate.parse(date, ofPattern(DATE_PATTERN))).let { call.respond(OK, it) }
            } ?: call.respond(BadRequest)
        }
    }
    route("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_LATEST_KPI_PATH") {
        get {
            when (val kpi = HousePowerKpiDao.latestKpi()) {
                null -> call.respond(NotFound)
                else -> call.respond(OK, kpi)
            }
        }
    }
    // Mean power of the rows in (until - minutes, until] for the KPI export (ADR-0021).
    // until: epoch millis, required; minutes: 1..60, default 5.
    get("/$DATA_ACCESSOR_API_V1_PATH/$DATA_ACCESSOR_READ_AVERAGE_POWER_PATH") {
        val until = call.parameters[UNTIL]?.toLongOrNull()
        val minutes = call.parameters[MINUTES]?.let { it.toLongOrNull() ?: -1L } ?: DEFAULT_AVERAGE_MINUTES
        when {
            until == null -> call.respondText("until (epoch millis) is required", status = BadRequest)
            minutes !in AVERAGE_MINUTES_RANGE ->
                call.respondText("minutes must be between 1 and 60", status = BadRequest)
            else -> when (val average = HousePowerKpiDao.averagePower(Instant.ofEpochMilli(until), minutes)) {
                null -> call.respond(NotFound)
                else -> call.respond(OK, average)
            }
        }
    }
}
