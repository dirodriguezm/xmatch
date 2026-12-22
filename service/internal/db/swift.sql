-- name: InsertSwift :exec
INSERT INTO swift (
    id,
    lsxps_id,
    ra,
    decl,
    err90,
    nearest_neighbour,
    nearest_neighbour_id,
    rate_band0,
    rate_band0_pos,
    rate_band0_neg,
    rate_band1,
    rate_band1_pos,
    rate_band1_neg,
    rate_band2,
    rate_band2_pos,
    rate_band2_neg,
    rate_band3,
    rate_band3_pos,
    rate_band3_neg,
    counts_band0,
    counts_band1,
    counts_band2,
    counts_band3,
    pvar_pchi_snapshot_band0,
    galactic_nh,
    which_pow,
    which_apec,
    pow_ecfo,
    pow_ecfu,
    pow_flux,
    pow_flux_pos,
    pow_flux_neg,
    pow_unabs_flux,
    pow_unabs_flux_pos,
    pow_unabs_flux_neg,
    apec_ecfo,
    apec_ecfu,
    apec_flux,
    apec_flux_pos,
    apec_flux_neg,
    apec_unabs_flux,
    apec_unabs_flux_pos,
    apec_unabs_flux_neg
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: GetSwift :one
SELECT swift.*, mastercat.ra, mastercat.dec
FROM swift
JOIN mastercat ON mastercat.id = swift.id
WHERE swift.id = ?;

-- name: BulkGetSwift :many
SELECT swift.*, mastercat.ra, mastercat.dec
FROM swift
JOIN mastercat ON mastercat.id = swift.id
WHERE swift.id IN (sqlc.slice(id));
