package com.microservices.auth;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import io.javalin.Javalin;
import io.javalin.http.Context;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.Statement;
import java.time.Instant;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;

public class AuthServer {

    private static final String DB_PATH = System.getenv().getOrDefault("DB_PATH", "/data/auth.db");
    private static final int PORT = Integer.parseInt(System.getenv().getOrDefault("PORT", "8001"));
    private static final ObjectMapper MAPPER = new ObjectMapper();

    public static void main(String[] args) throws Exception {
        initDatabase();

        Javalin app = Javalin.create(config -> {
            config.http.defaultContentType = "application/json";
        });

        app.get("/", AuthServer::statusHandler);
        app.get("/health", AuthServer::statusHandler);
        app.get("/auth/status", AuthServer::statusHandler);

        app.post("/auth/login", AuthServer::loginHandler);
        app.post("/login", AuthServer::loginHandler);

        app.post("/auth/register", AuthServer::registerHandler);
        app.get("/auth/logs", AuthServer::logsHandler);
        app.get("/auth/credentials", AuthServer::credentialsHandler);

        app.exception(Exception.class, (e, ctx) -> {
            Map<String, Object> err = new LinkedHashMap<>();
            err.put("error", "Error interno del servidor");
            err.put("detail", e.getMessage());
            ctx.status(500).json(err);
        });

        app.start("0.0.0.0", PORT);
    }

    private static Connection getConnection() throws Exception {
        File dbFile = new File(DB_PATH);
        File parent = dbFile.getParentFile();
        if (parent != null && !parent.exists()) {
            parent.mkdirs();
        }
        return DriverManager.getConnection("jdbc:sqlite:" + DB_PATH);
    }

    private static String sha256(String raw) throws Exception {
        MessageDigest digest = MessageDigest.getInstance("SHA-256");
        byte[] encoded = digest.digest(raw.getBytes(StandardCharsets.UTF_8));
        StringBuilder sb = new StringBuilder();
        for (byte b : encoded) {
            sb.append(String.format("%02x", b));
        }
        return sb.toString();
    }

    private static void initDatabase() throws Exception {
        try (Connection conn = getConnection(); Statement stmt = conn.createStatement()) {
            stmt.execute("""
                CREATE TABLE IF NOT EXISTS auth_credentials (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    username TEXT NOT NULL UNIQUE,
                    password_hash TEXT NOT NULL,
                    created_at TEXT NOT NULL
                )
            """);

            stmt.execute("""
                CREATE TABLE IF NOT EXISTS auth_logs (
                    id INTEGER PRIMARY KEY AUTOINCREMENT,
                    username TEXT NOT NULL,
                    valid INTEGER NOT NULL,
                    token TEXT,
                    message TEXT NOT NULL,
                    created_at TEXT NOT NULL
                )
            """);

            try (ResultSet rs = stmt.executeQuery("SELECT COUNT(*) AS total FROM auth_credentials")) {
                if (rs.next() && rs.getInt("total") == 0) {
                    seedCredential(conn, "admin@ejemplo.com", "admin123");
                    seedCredential(conn, "usuario@ejemplo.com", "clave123");
                }
            }
        }
    }

    private static void seedCredential(Connection conn, String username, String rawPassword) throws Exception {
        String sql = "INSERT INTO auth_credentials (username, password_hash, created_at) VALUES (?, ?, ?)";
        try (PreparedStatement ps = conn.prepareStatement(sql)) {
            ps.setString(1, username.toLowerCase().trim());
            ps.setString(2, sha256(rawPassword));
            ps.setString(3, Instant.now().toString());
            ps.executeUpdate();
        }
    }

    private static void statusHandler(Context ctx) throws Exception {
        int accounts = 0;
        int attempts = 0;
        try (Connection conn = getConnection(); Statement stmt = conn.createStatement()) {
            try (ResultSet rs = stmt.executeQuery("SELECT COUNT(*) AS total FROM auth_credentials")) {
                if (rs.next()) accounts = rs.getInt("total");
            }
            try (ResultSet rs = stmt.executeQuery("SELECT COUNT(*) AS total FROM auth_logs")) {
                if (rs.next()) attempts = rs.getInt("total");
            }
        }

        Map<String, Object> res = new LinkedHashMap<>();
        res.put("status", "ok");
        res.put("service", "Auth API");
        res.put("language", "Java");
        res.put("port", PORT);
        res.put("database", DB_PATH);
        res.put("registered_credentials", accounts);
        res.put("recorded_auth_attempts", attempts);
        ctx.status(200).json(res);
    }

    private static Map<String, Object> parseBody(Context ctx) {
        try {
            if (ctx.body().isBlank()) {
                return Map.of();
            }
            return MAPPER.readValue(ctx.body(), new TypeReference<Map<String, Object>>() {});
        } catch (Exception e) {
            return null;
        }
    }

    private static String extractIdentifier(Map<String, Object> body) {
        Object userObj = body.get("username");
        if (userObj == null || userObj.toString().isBlank()) {
            userObj = body.get("email");
        }
        return userObj == null ? "" : userObj.toString().trim().toLowerCase();
    }

    private static void registerHandler(Context ctx) throws Exception {
        Map<String, Object> body = parseBody(ctx);
        if (body == null) {
            ctx.status(400).json(Map.of("error", "Cuerpo JSON inválido"));
            return;
        }

        String identifier = extractIdentifier(body);
        String password = body.get("password") == null ? "" : body.get("password").toString();

        if (identifier.isBlank() || password.length() < 4) {
            ctx.status(400).json(Map.of(
                "error", "Se requiere 'username' (o 'email') y 'password' de al menos 4 caracteres"
            ));
            return;
        }

        String now = Instant.now().toString();
        try (Connection conn = getConnection();
             PreparedStatement ps = conn.prepareStatement(
                 "INSERT INTO auth_credentials (username, password_hash, created_at) VALUES (?, ?, ?)",
                 Statement.RETURN_GENERATED_KEYS
             )) {
            ps.setString(1, identifier);
            ps.setString(2, sha256(password));
            ps.setString(3, now);
            ps.executeUpdate();

            int id = 0;
            try (ResultSet keys = ps.getGeneratedKeys()) {
                if (keys.next()) id = keys.getInt(1);
            }

            Map<String, Object> res = new LinkedHashMap<>();
            res.put("message", "Credenciales registradas exitosamente");
            res.put("credential", Map.of(
                "id", id,
                "username", identifier,
                "created_at", now
            ));
            ctx.status(201).json(res);
        } catch (Exception e) {
            if (e.getMessage() != null && e.getMessage().contains("UNIQUE")) {
                ctx.status(409).json(Map.of("error", "El usuario o correo ya tiene credenciales registradas"));
            } else {
                throw e;
            }
        }
    }

    private static void loginHandler(Context ctx) throws Exception {
        Map<String, Object> body = parseBody(ctx);
        if (body == null) {
            ctx.status(400).json(Map.of(
                "valid", false,
                "authenticated", false,
                "message", "Formato JSON inválido"
            ));
            return;
        }

        String identifier = extractIdentifier(body);
        String password = body.get("password") == null ? "" : body.get("password").toString();

        if (identifier.isBlank() || password.isBlank()) {
            ctx.status(400).json(Map.of(
                "valid", false,
                "authenticated", false,
                "message", "Debe proporcionar 'username' (o 'email') y 'password'"
            ));
            return;
        }

        boolean isValid = false;
        String inputHash = sha256(password);
        String now = Instant.now().toString();

        try (Connection conn = getConnection()) {
            try (PreparedStatement ps = conn.prepareStatement(
                "SELECT password_hash FROM auth_credentials WHERE username = ?"
            )) {
                ps.setString(1, identifier);
                try (ResultSet rs = ps.executeQuery()) {
                    if (rs.next()) {
                        String storedHash = rs.getString("password_hash");
                        isValid = storedHash.equals(inputHash);
                    }
                }
            }

            String token = isValid ? UUID.randomUUID().toString() : null;
            String message = isValid
                ? "Credenciales válidas. Autenticación exitosa"
                : "Credenciales inválidas. Usuario o contraseña incorrectos";

            try (PreparedStatement logPs = conn.prepareStatement(
                "INSERT INTO auth_logs (username, valid, token, message, created_at) VALUES (?, ?, ?, ?, ?)"
            )) {
                logPs.setString(1, identifier);
                logPs.setInt(2, isValid ? 1 : 0);
                logPs.setString(3, token);
                logPs.setString(4, message);
                logPs.setString(5, now);
                logPs.executeUpdate();
            }

            Map<String, Object> res = new LinkedHashMap<>();
            res.put("valid", isValid);
            res.put("authenticated", isValid);
            res.put("username", identifier);
            res.put("message", message);
            if (isValid) {
                res.put("token", token);
            }
            res.put("timestamp", now);

            ctx.status(isValid ? 200 : 401).json(res);
        }
    }

    private static void logsHandler(Context ctx) throws Exception {
        List<Map<String, Object>> logs = new ArrayList<>();
        try (Connection conn = getConnection();
             Statement stmt = conn.createStatement();
             ResultSet rs = stmt.executeQuery("SELECT * FROM auth_logs ORDER BY id DESC")) {
            while (rs.next()) {
                Map<String, Object> item = new LinkedHashMap<>();
                item.put("id", rs.getInt("id"));
                item.put("username", rs.getString("username"));
                item.put("valid", rs.getInt("valid") == 1);
                item.put("token", rs.getString("token"));
                item.put("message", rs.getString("message"));
                item.put("created_at", rs.getString("created_at"));
                logs.add(item);
            }
        }
        Map<String, Object> res = new LinkedHashMap<>();
        res.put("count", logs.size());
        res.put("logs", logs);
        ctx.status(200).json(res);
    }

    private static void credentialsHandler(Context ctx) throws Exception {
        List<Map<String, Object>> creds = new ArrayList<>();
        try (Connection conn = getConnection();
             Statement stmt = conn.createStatement();
             ResultSet rs = stmt.executeQuery("SELECT id, username, created_at FROM auth_credentials ORDER BY id ASC")) {
            while (rs.next()) {
                Map<String, Object> item = new LinkedHashMap<>();
                item.put("id", rs.getInt("id"));
                item.put("username", rs.getString("username"));
                item.put("created_at", rs.getString("created_at"));
                creds.add(item);
            }
        }
        Map<String, Object> res = new LinkedHashMap<>();
        res.put("count", creds.size());
        res.put("credentials", creds);
        ctx.status(200).json(res);
    }
}
