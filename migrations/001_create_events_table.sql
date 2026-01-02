-- Create events table
-- This table stores event information with UUID primary key

CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    -- Ensure start_time is before end_time
    CONSTRAINT check_start_before_end CHECK (start_time < end_time)
);

-- Create index on start_time for efficient querying by date range
CREATE INDEX IF NOT EXISTS idx_events_start_time ON events(start_time);

-- Create index on created_at for efficient querying by creation date
CREATE INDEX IF NOT EXISTS idx_events_created_at ON events(created_at);

