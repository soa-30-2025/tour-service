CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS tours (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  author_id UUID NOT NULL,
  name TEXT NOT NULL,
  description TEXT NOT NULL,
  difficulty TEXT NOT NULL,
  tags TEXT[] DEFAULT '{}',
  price DECIMAL(10,2) DEFAULT 0,
  length_km DOUBLE PRECISION DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'draft',
  travel_times JSONB DEFAULT '{}'::jsonb,
  departure_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now(),
  published_at TIMESTAMPTZ,
  archived_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS keypoints (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tour_id UUID NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
  "order" INT NOT NULL DEFAULT 0,
  name TEXT,
  description TEXT,
  lat DOUBLE PRECISION NOT NULL,
  lon DOUBLE PRECISION NOT NULL,
  image_path TEXT,
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS reviews (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tour_id UUID REFERENCES tours(id) ON DELETE CASCADE,
    tourist_id UUID NOT NULL,
    rating INTEGER NOT NULL CHECK (rating >= 1 AND rating <= 5),
    comment TEXT,
    visit_date TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    images TEXT[] DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS tour_executions (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tour_id UUID NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
  tourist_id UUID NOT NULL,
  status TEXT NOT NULL DEFAULT 'active', 
  lat DOUBLE PRECISION,
  lng DOUBLE PRECISION,
  start_time TIMESTAMPTZ DEFAULT now(),
  end_time TIMESTAMPTZ,
  last_activity TIMESTAMPTZ DEFAULT now(),
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS completed_keypoints (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  tour_execution_id UUID NOT NULL REFERENCES tour_executions(id) ON DELETE CASCADE,
  keypoint_id UUID NOT NULL REFERENCES keypoints(id) ON DELETE CASCADE,
  completed_time TIMESTAMPTZ DEFAULT now(),
  created_at TIMESTAMPTZ DEFAULT now(),
  
  UNIQUE(tour_execution_id, keypoint_id)
);

CREATE INDEX IF NOT EXISTS idx_tour_executions_tourist_id ON tour_executions(tourist_id);
CREATE INDEX IF NOT EXISTS idx_tour_executions_tour_id ON tour_executions(tour_id);
CREATE INDEX IF NOT EXISTS idx_tour_executions_status ON tour_executions(status);
CREATE INDEX IF NOT EXISTS idx_tour_executions_last_activity ON tour_executions(last_activity);
CREATE INDEX IF NOT EXISTS idx_completed_keypoints_execution_id ON completed_keypoints(tour_execution_id);
CREATE INDEX IF NOT EXISTS idx_completed_keypoints_keypoint_id ON completed_keypoints(keypoint_id);
CREATE INDEX IF NOT EXISTS idx_keypoints_tour_order ON keypoints (tour_id, "order");

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
   NEW.updated_at = now();
   RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER trg_keypoints_updated_at
BEFORE UPDATE ON keypoints
FOR EACH ROW EXECUTE PROCEDURE update_updated_at_column();

CREATE OR REPLACE FUNCTION trg_update_archived_at()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'archived' AND (OLD.status IS DISTINCT FROM 'archived') THEN
        NEW.archived_at = now();
    ELSIF NEW.status <> 'archived' THEN
        NEW.archived_at = NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_tours_archived_at
BEFORE UPDATE ON tours
FOR EACH ROW
EXECUTE PROCEDURE trg_update_archived_at();

CREATE OR REPLACE FUNCTION trg_update_published_at()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'published' AND (OLD.status IS DISTINCT FROM 'published') THEN
        NEW.published_at = now();
    ELSIF NEW.status <> 'published' THEN
        NEW.published_at = NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_tours_published_at
BEFORE UPDATE ON tours
FOR EACH ROW
EXECUTE PROCEDURE trg_update_published_at();

CREATE INDEX IF NOT EXISTS idx_keypoints_tour_order ON keypoints (tour_id, "order");

