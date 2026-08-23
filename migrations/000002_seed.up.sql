INSERT INTO tenants(id,name,timezone)
VALUES ('demo-tenant','确定性演示工厂','Asia/Shanghai')
ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name,timezone=EXCLUDED.timezone;
