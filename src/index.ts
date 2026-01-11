import { Container, loadBalance, getContainer } from "@cloudflare/containers";
import { Hono } from "hono";

export class MyContainer extends Container {
  // Port the container listens on (default: 8080)
  defaultPort = 8080;
  // Time before container sleeps due to inactivity (default: 30s)
  sleepAfter = "30m"; // Increased for Discord bot to stay connected
  // Disable manual start - container will start automatically
  manualStart = false;
  
  // Pass environment variables to container
  constructor(state: DurableObjectState, env: any) {
    super(state, env);
    this.envVars = {
      DISCORD_TOKEN: env.DISCORD_TOKEN || "",
      CF_ACCOUNT_ID: env.CF_ACCOUNT_ID || "",
      CF_API_TOKEN: env.CF_API_TOKEN || "",
      CF_RAG_NAME: env.CF_RAG_NAME || "",
    };
  }

  // Optional lifecycle hooks
  override onStart() {
    console.log("Container successfully started");
  }

  override onStop() {
    console.log("Container successfully shut down");
  }

  override onError(error: unknown) {
    console.log("Container error:", error);
  }
}

// Create Hono app with proper typing for Cloudflare Workers
const app = new Hono<{
  Bindings: { 
    MY_CONTAINER: DurableObjectNamespace<MyContainer>;
    DISCORD_TOKEN: string;
    CF_ACCOUNT_ID: string;
    CF_API_TOKEN: string;
    CF_RAG_NAME: string;
  };
}>();

// Home route with available endpoints
app.get("/", (c) => {
  return c.text(
    "Church Talk Generator Bot - Available endpoints:\n" +
      "GET /bot/start - Start the Discord bot\n" +
      "GET /bot/health - Check bot health status\n" +
      "GET /bot/stop - Stop the Discord bot\n" +
      "GET /container/<ID> - Start a container for each ID\n" +
      "GET /lb - Load balance requests over multiple containers\n" +
      "GET /singleton - Get a single specific container instance",
  );
});

// Route requests to a specific container using the container ID
app.get("/container/:id", async (c) => {
  const id = c.req.param("id");
  const containerId = c.env.MY_CONTAINER.idFromName(`/container/${id}`);
  const container = c.env.MY_CONTAINER.get(containerId);
  return await container.fetch(c.req.raw);
});

// Demonstrate error handling - this route forces a panic in the container
app.get("/error", async (c) => {
  const container = getContainer(c.env.MY_CONTAINER, "error-test");
  return await container.fetch(c.req.raw);
});

// Load balance requests across multiple containers
app.get("/lb", async (c) => {
  const container = await loadBalance(c.env.MY_CONTAINER, 3);
  return await container.fetch(c.req.raw);
});

// Get a single container instance (singleton pattern)
app.get("/singleton", async (c) => {
  const container = getContainer(c.env.MY_CONTAINER);
  return await container.fetch(c.req.raw);
});

// Discord bot management routes
app.get("/bot/start", async (c) => {
  const containerId = c.env.MY_CONTAINER.idFromName("discord-bot");
  const container = c.env.MY_CONTAINER.get(containerId);
  
  try {
    // Container will auto-start with environment variables from constructor
    // Just check if it's running
    const healthResponse = await container.fetch(
      new Request("http://container/health", {
        method: "GET",
      })
    );
    
    if (healthResponse.ok) {
      return c.json({
        success: true,
        message: "Discord bot is running",
        status: await healthResponse.text()
      });
    } else {
      return c.json({
        success: false,
        message: "Container health check failed",
        details: await healthResponse.text()
      }, 500);
    }
  } catch (error) {
    return c.json({
      success: false,
      message: "Failed to check container status",
      error: error instanceof Error ? error.message : "Unknown error"
    }, 500);
  }
});

app.get("/bot/health", async (c) => {
  const containerId = c.env.MY_CONTAINER.idFromName("discord-bot");
  const container = c.env.MY_CONTAINER.get(containerId);
  
  try {
    const response = await container.fetch(
      new Request("http://container/health", {
        method: "GET",
      })
    );
    
    return c.json({
      success: response.ok,
      status: response.ok ? "healthy" : "unhealthy",
      message: await response.text()
    });
  } catch (error) {
    return c.json({
      success: false,
      status: "error",
      message: "Container not responding"
    }, 503);
  }
});

app.get("/bot/stop", async (c) => {
  // Note: Containers will automatically stop when idle
  // This endpoint is for manual shutdown if needed
  return c.json({
    success: true,
    message: "Discord bot will stop when idle (30 minutes)"
  });
});

// Force restart the bot with fresh environment
app.get("/bot/restart", async (c) => {
  // Create a new container instance to force a restart
  const containerId = c.env.MY_CONTAINER.idFromName("discord-bot-" + Date.now());
  const container = c.env.MY_CONTAINER.get(containerId);
  
  try {
    // Container will auto-start with environment variables
    // Wait a moment for container to initialize
    await new Promise(resolve => setTimeout(resolve, 2000));
    
    const response = await container.fetch(
      new Request("http://container/", {
        method: "GET",
      })
    );
    
    return c.text(await response.text());
  } catch (error) {
    return c.json({
      success: false,
      error: error instanceof Error ? error.message : "Unknown error",
    }, 500);
  }
});

// Debug route to check container info
app.get("/bot/info", async (c) => {
  const containerId = c.env.MY_CONTAINER.idFromName("discord-bot");
  const container = c.env.MY_CONTAINER.get(containerId);
  
  try {
    const response = await container.fetch(
      new Request("http://container/", {
        method: "GET",
      })
    );
    
    return c.text(await response.text());
  } catch (error) {
    return c.json({
      success: false,
      error: error instanceof Error ? error.message : "Unknown error",
    }, 500);
  }
});

// Debug endpoint to check Worker environment
app.get("/debug/env", async (c) => {
  return c.json({
    hasDiscordToken: !!c.env.DISCORD_TOKEN,
    hasCFAPIToken: !!c.env.CF_API_TOKEN,
    discordTokenLength: c.env.DISCORD_TOKEN ? c.env.DISCORD_TOKEN.length : 0,
    cfAPITokenLength: c.env.CF_API_TOKEN ? c.env.CF_API_TOKEN.length : 0,
    CFAccountID: c.env.CF_ACCOUNT_ID || "not set",
    CFRAGName: c.env.CF_RAG_NAME || "not set",
    envKeys: Object.keys(c.env)
  });
});

// Test AutoRAG endpoint
app.get("/test/rag", async (c) => {
  const query = c.req.query("q") || "What does the scripture say about faith?";
  
  // Use a container for testing - it will auto-start with credentials
  const containerId = c.env.MY_CONTAINER.idFromName("test-rag-" + Date.now());
  const container = c.env.MY_CONTAINER.get(containerId);
  
  // Wait for container to initialize
  await new Promise(resolve => setTimeout(resolve, 1000));
  
  try {
    const response = await container.fetch(
      new Request(`http://container/test-rag?q=${encodeURIComponent(query)}`, {
        method: "GET",
      })
    );
    
    const text = await response.text();
    if (response.ok) {
      return c.text(text);
    } else {
      return c.text(`Error: ${text}`, 500);
    }
  } catch (error) {
    return c.json({
      success: false,
      error: error instanceof Error ? error.message : "Unknown error",
    }, 500);
  }
});

export default app;
