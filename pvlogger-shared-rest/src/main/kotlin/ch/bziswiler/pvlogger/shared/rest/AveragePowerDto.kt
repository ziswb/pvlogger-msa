package ch.bziswiler.pvlogger.shared.rest

import kotlinx.serialization.Serializable

/**
 * Mean of the KPI rows' powers (kW, unrounded) with `date_created` in `(from, until]`
 * (epoch millis); [samples] is how many rows went into it. The KPI export sends these
 * as `<keyPrefix>_*_avg_w` (ADR-0021, amended 2026-12-21).
 */
@Serializable
data class AveragePowerDto(
    val from: Long = 0,
    val until: Long = 0,
    val samples: Int = 0,
    val solarPower: Double = 0.0,
    val solarToGridPower: Double = 0.0,
    val gridToHousePower: Double = 0.0,
    val ownConsumption: Double = 0.0,
)
