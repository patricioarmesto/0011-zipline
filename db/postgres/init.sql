-- Postgres es la fuente de verdad: si algo no está acá, no pasó.
CREATE TABLE deliveries (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    hub_id             text NOT NULL,
    dest_lat           float NOT NULL,
    dest_lng           float NOT NULL,
    weight_kg          float NOT NULL CHECK (weight_kg > 0 AND weight_kg <= 2),
    drone_id           text,
    status             text NOT NULL CHECK (status IN ('queued','assigned','flying','delivered','failed')),
    created_at         timestamptz NOT NULL DEFAULT now(),
    -- Los dos datos del despegue alcanzan para recalcular el vuelo en cualquier
    -- momento: la posición no se guarda acá.
    battery_at_takeoff int,
    took_off_at        timestamptz
);
-- El asignador y el simulador preguntan por estado todo el tiempo.
CREATE INDEX deliveries_status_idx ON deliveries (status, created_at);

CREATE TABLE drones (
    id      text PRIMARY KEY,
    hub_id  text NOT NULL,
    lat     float NOT NULL,
    lng     float NOT NULL,
    battery int NOT NULL CHECK (battery BETWEEN 0 AND 100),
    status  text NOT NULL CHECK (status IN ('available','busy','maintenance'))
);

-- Dos drones por hub, en las coordenadas de internal/domain.Hubs.
INSERT INTO drones (id, hub_id, lat, lng, battery, status) VALUES
    ('drone-norte-1',  'hub-norte',  -34.5600, -58.4600, 100, 'available'),
    ('drone-norte-2',  'hub-norte',  -34.5600, -58.4600, 100, 'available'),
    ('drone-centro-1', 'hub-centro', -34.6037, -58.3816, 100, 'available'),
    ('drone-centro-2', 'hub-centro', -34.6037, -58.3816, 100, 'available'),
    ('drone-sur-1',    'hub-sur',    -34.6600, -58.4300, 100, 'available'),
    ('drone-sur-2',    'hub-sur',    -34.6600, -58.4300, 100, 'available');
