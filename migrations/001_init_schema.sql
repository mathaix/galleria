-- Initial schema for Prompt Universe

-- Users table
CREATE TABLE IF NOT EXISTS users (
    user_id VARCHAR(255) PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_username ON users(username);

-- Scenes table
CREATE TABLE IF NOT EXISTS scenes (
    scene_id VARCHAR(255) PRIMARY KEY,
    designer_id VARCHAR(255) NOT NULL REFERENCES users(user_id),
    title VARCHAR(500) NOT NULL,
    description TEXT,
    base_image_url TEXT,
    template TEXT NOT NULL,
    style_tail TEXT,
    spec_json JSONB NOT NULL,
    supply_total INTEGER NOT NULL CHECK (supply_total > 0),
    minted_count INTEGER NOT NULL DEFAULT 0 CHECK (minted_count >= 0 AND minted_count <= supply_total),
    deck_seed VARCHAR(255) NOT NULL,
    deck_json JSONB NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT', 'PUBLISHED')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_scenes_designer ON scenes(designer_id);
CREATE INDEX idx_scenes_status ON scenes(status);
CREATE INDEX idx_scenes_created_at ON scenes(created_at DESC);

-- Editions table
CREATE TABLE IF NOT EXISTS editions (
    edition_id VARCHAR(255) PRIMARY KEY,
    scene_id VARCHAR(255) NOT NULL REFERENCES scenes(scene_id),
    serial INTEGER NOT NULL CHECK (serial > 0),
    combo_json JSONB NOT NULL,
    prompt_text TEXT NOT NULL,
    image_url TEXT,
    image_hash VARCHAR(255),
    owner_user_id VARCHAR(255) REFERENCES users(user_id),
    status VARCHAR(50) NOT NULL DEFAULT 'MINTED' CHECK (status IN ('MINTED', 'PROCESSING', 'RENDER_FAILED')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(scene_id, serial)
);

CREATE INDEX idx_editions_scene ON editions(scene_id);
CREATE INDEX idx_editions_owner ON editions(owner_user_id);
CREATE INDEX idx_editions_serial ON editions(scene_id, serial);
CREATE INDEX idx_editions_created_at ON editions(created_at DESC);

-- Renders table (optional tracking of non-scarce plays)
CREATE TABLE IF NOT EXISTS renders (
    render_id VARCHAR(255) PRIMARY KEY,
    scene_id VARCHAR(255) NOT NULL REFERENCES scenes(scene_id),
    user_id VARCHAR(255) REFERENCES users(user_id),
    combo_json JSONB NOT NULL,
    prompt_text TEXT NOT NULL,
    image_url TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_renders_scene ON renders(scene_id);
CREATE INDEX idx_renders_user ON renders(user_id);
CREATE INDEX idx_renders_created_at ON renders(created_at DESC);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_scenes_updated_at BEFORE UPDATE ON scenes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_editions_updated_at BEFORE UPDATE ON editions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
