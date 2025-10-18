class TicTacToeGame {
  constructor() {
    this.ws = null;
    this.playerID = this.generatePlayerID();
    this.playerName = "";
    this.gameID = "";
    this.playerRole = "";
    this.gameState = null;
    this.isConnected = false;

    this.initializeElements();
    this.attachEventListeners();
    this.updateConnectionStatus(false);
  }

  generatePlayerID() {
    return "player_" + Math.random().toString(36).substr(2, 9);
  }

  initializeElements() {
    // Screens
    this.setupScreen = document.getElementById("setup-screen");
    this.matchmakingScreen = document.getElementById("matchmaking-screen");
    this.gameScreen = document.getElementById("game-screen");
    this.leaderboardScreen = document.getElementById("leaderboard-screen");

    // Setup elements
    this.playerNameInput = document.getElementById("player-name");
    this.matchmakeBtn = document.getElementById("matchmake-btn");
    this.createGameBtn = document.getElementById("create-game-btn");
    this.leaderboardBtn = document.getElementById("leaderboard-btn");
    this.joinGameIDInput = document.getElementById("join-game-id");
    this.joinGameBtn = document.getElementById("join-game-btn");

    // Matchmaking elements
    this.queueStatus = document.getElementById("queue-status");
    this.cancelMatchmakeBtn = document.getElementById("cancel-matchmake-btn");

    // Game elements
    this.playerXCard = document.getElementById("player-x");
    this.playerOCard = document.getElementById("player-o");
    this.turnIndicator = document.getElementById("turn-indicator");
    this.gameIDDisplay = document.getElementById("game-id");
    this.gameBoard = document.querySelector(".board");
    this.resignBtn = document.getElementById("resign-btn");
    this.newGameBtn = document.getElementById("new-game-btn");

    // Leaderboard elements
    this.leaderboardList = document.getElementById("leaderboard-list");
    this.backFromLeaderboardBtn = document.getElementById(
      "back-from-leaderboard"
    );
    this.playAgainBtn = document.getElementById("play-again-btn");

    // Status elements
    this.statusIndicator = document.getElementById("status-indicator");
    this.statusText = document.getElementById("status-text");
    this.toastContainer = document.getElementById("toast-container");

    // Board cells
    this.cells = document.querySelectorAll(".cell");
  }

  attachEventListeners() {
    // Setup screen
    this.matchmakeBtn.addEventListener("click", () => this.startMatchmaking());
    this.createGameBtn.addEventListener("click", () =>
      this.createPrivateGame()
    );
    this.leaderboardBtn.addEventListener("click", () => this.showLeaderboard());
    this.joinGameBtn.addEventListener("click", () => this.joinGame());

    // Matchmaking screen
    this.cancelMatchmakeBtn.addEventListener("click", () =>
      this.cancelMatchmaking()
    );

    // Game screen
    this.resignBtn.addEventListener("click", () => this.resign());
    this.newGameBtn.addEventListener("click", () => this.backToMenu());

    // Leaderboard screen
    this.backFromLeaderboardBtn.addEventListener("click", () =>
      this.backToMenu()
    );
    if (this.playAgainBtn) {
      this.playAgainBtn.addEventListener("click", () => this.backToMenu());
    }

    // Board clicks
    this.cells.forEach((cell, index) => {
      cell.addEventListener("click", () => this.makeMove(index));
    });

    // Enter key handlers
    this.playerNameInput.addEventListener("keypress", (e) => {
      if (e.key === "Enter") {
        this.startMatchmaking();
      }
    });

    this.joinGameIDInput.addEventListener("keypress", (e) => {
      if (e.key === "Enter") {
        this.joinGame();
      }
    });
  }

  showScreen(screenName) {
    document.querySelectorAll(".screen").forEach((screen) => {
      screen.classList.remove("active");
    });

    switch (screenName) {
      case "setup":
        this.setupScreen.classList.add("active");
        break;
      case "matchmaking":
        this.matchmakingScreen.classList.add("active");
        break;
      case "game":
        this.gameScreen.classList.add("active");
        break;
      case "leaderboard":
        this.leaderboardScreen.classList.add("active");
        break;
    }
  }

  validatePlayerName() {
    const name = this.playerNameInput.value.trim();
    if (!name || name.length < 2) {
      this.showToast("Please enter a name (at least 2 characters)", "error");
      return false;
    }
    this.playerName = name;
    return true;
  }

  async startMatchmaking() {
    if (!this.validatePlayerName()) return;

    try {
      const response = await fetch("/api/v1/matchmake", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          player_id: this.playerID,
          display_name: this.playerName,
        }),
      });

      const data = await response.json();

      console.log("Matchmaking response:", data);

      if (data.status === "matched") {
        console.log("Matchmaking response matched:", data);
        this.showToast("Match found! Connecting...", "success");
        this.connectWebSocket();
      } else if (data.status === "queued") {
        console.log("Matchmaking response queued:", data);
        this.showScreen("matchmaking");
        this.queueStatus.textContent = `Position in queue: ${data.queue_pos}`;
        this.connectWebSocket();
      }
    } catch (error) {
      this.showToast("Failed to connect to matchmaking", "error");
      console.error("Matchmaking error:", error);
    }
  }

  async createPrivateGame() {
    if (!this.validatePlayerName()) return;

    try {
      const response = await fetch("/api/v1/create", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          player_id: this.playerID,
          display_name: this.playerName,
          private: true,
        }),
      });

      const data = await response.json();

      if (data.status === "created") {
        this.gameID = data.game_id;
        this.playerRole = data.role;
        this.showToast(`Game created! ID: ${this.gameID}`, "success");
        this.connectWebSocket(this.gameID);
      }
    } catch (error) {
      this.showToast("Failed to create game", "error");
      console.error("Create game error:", error);
    }
  }

  async showLeaderboard() {
    try {
      const response = await fetch("/api/v1/leaderboard");
      const leaderboard = await response.json();

      this.renderLeaderboard(leaderboard);
      this.showScreen("leaderboard");

      // Hide play again button when accessing leaderboard from menu
      if (this.playAgainBtn) {
        this.playAgainBtn.style.display = "none";
      }
    } catch (error) {
      this.showToast("Failed to load leaderboard", "error");
      console.error("Leaderboard error:", error);
    }
  }

  async joinGame() {
    if (!this.validatePlayerName()) return;

    const gameID = this.joinGameIDInput.value.trim();
    if (!gameID) {
      this.showToast("Please enter a valid Game ID", "error");
      return;
    }

    try {
      const response = await fetch("/api/v1/join", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          game_id: gameID,
          player_id: this.playerID,
          display_name: this.playerName,
        }),
      });

      if (!response.ok) {
        const text = await response.text();
        this.showToast(text || "Failed to join game", "error");
        return;
      }

      const data = await response.json();
      if (data.status === "joined") {
        this.gameID = data.game_id;
        this.playerRole = data.role;
        this.showToast(
          `Joined game ${this.gameID} as ${this.playerRole}`,
          "success"
        );
        this.connectWebSocket(this.gameID);
      }
    } catch (error) {
      this.showToast("Failed to join game", "error");
      console.error("Join game error:", error);
    }
  }

  async showLeaderboardAfterGame() {
    try {
      const response = await fetch("/api/v1/leaderboard");
      const leaderboard = await response.json();

      this.renderLeaderboard(leaderboard);
      this.showScreen("leaderboard");

      // Show play again button in leaderboard
      if (this.playAgainBtn) {
        this.playAgainBtn.style.display = "block";
      }

      this.showToast("Game finished! Check the leaderboard", "success");
    } catch (error) {
      this.showToast("Failed to load leaderboard", "error");
      console.error("Leaderboard error:", error);
    }
  }

  renderLeaderboard(leaderboard) {
    if (!leaderboard || leaderboard.length === 0) {
      this.leaderboardList.innerHTML = `
        <div style="text-align: center; color: rgba(255,255,255,0.8); padding: 40px 20px;">
          <div style="font-size: 3rem; margin-bottom: 16px;">🎮</div>
          <p style="font-size: 1.1rem; margin-bottom: 8px;">No games played yet</p>
          <p style="font-size: 0.9rem; opacity: 0.7;">Be the first to play!</p>
        </div>
      `;
      return;
    }

    // Sort by score (descending)
    leaderboard.sort((a, b) => b.score - a.score);

    this.leaderboardList.innerHTML = leaderboard
      .map((player, index) => {
        const totalGames = player.wins + player.losses + player.draws;
        const winRate =
          totalGames > 0 ? Math.round((player.wins / totalGames) * 100) : 0;

        let rankIcon = "👤";
        if (index === 0) rankIcon = "🥇";
        else if (index === 1) rankIcon = "🥈";
        else if (index === 2) rankIcon = "🥉";

        return `
          <div class="leaderboard-item">
            <span class="rank">${rankIcon} #${index + 1}</span>
            <div class="player-info">
              <div class="player-name-lb">${player.name}</div>
              <div class="player-stats">${player.wins}W • ${player.losses}L • ${
          player.draws
        }D • ${winRate}% WR</div>
            </div>
            <div class="score">${player.score}</div>
          </div>
        `;
      })
      .join("");
  }

  connectWebSocket(gameID = "") {
    const wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const wsUrl = `${wsProtocol}//${window.location.host}/ws?player_id=${
      this.playerID
    }&name=${encodeURIComponent(this.playerName)}${
      gameID ? `&game_id=${gameID}` : ""
    }`;

    this.ws = new WebSocket(wsUrl);

    this.ws.onopen = () => {
      this.isConnected = true;
      this.updateConnectionStatus(true);
      this.showToast("Connected to server", "success");
    };

    this.ws.onmessage = (event) => {
      const message = JSON.parse(event.data);
      this.handleWebSocketMessage(message);
    };

    this.ws.onclose = () => {
      this.isConnected = false;
      this.updateConnectionStatus(false);
      this.showToast("Connection lost", "error");
    };

    this.ws.onerror = (error) => {
      console.error("WebSocket error:", error);
      this.showToast("Connection error", "error");
    };
  }

  handleWebSocketMessage(message) {
    switch (message.type) {
      case "info":
        if (message.data.message === "matched") {
          this.gameID = message.data.game_id;
          this.playerRole = message.data.role;
          this.showToast("Match found!", "success");
        }
        break;

      case "state":
        this.gameState = message.data;
        this.updateGameDisplay();
        this.showScreen("game");
        break;

      case "error":
        this.showToast(message.data, "error");
        break;
    }
  }

  updateGameDisplay() {
    if (!this.gameState) return;

    // Update game ID
    this.gameIDDisplay.textContent = `Game ID: ${this.gameState.id}`;

    // Update players
    const playerX = this.gameState.players?.X;
    const playerO = this.gameState.players?.O;

    if (playerX) {
      this.playerXCard.querySelector(".player-name").textContent = playerX.name;
      if (this.gameState.next === "X" && this.gameState.status === "playing") {
        this.playerXCard.classList.add("active");
      } else {
        this.playerXCard.classList.remove("active");
      }
    }

    if (playerO) {
      this.playerOCard.querySelector(".player-name").textContent = playerO.name;
      if (this.gameState.next === "O" && this.gameState.status === "playing") {
        this.playerOCard.classList.add("active");
      } else {
        this.playerOCard.classList.remove("active");
      }
    }

    // Update turn indicator
    if (this.gameState.status === "finished") {
      if (this.gameState.winner === "draw") {
        this.turnIndicator.textContent = "🤝 It's a draw!";
      } else {
        const winnerName =
          this.gameState.players?.[this.gameState.winner]?.name ||
          this.gameState.winner;
        this.turnIndicator.textContent = `🎉 ${winnerName} wins!`;
      }

      // Show leaderboard after game finishes with a delay
      setTimeout(() => {
        this.showLeaderboardAfterGame();
      }, 3000);
    } else if (this.gameState.status === "playing") {
      if (this.gameState.next === this.playerRole) {
        this.turnIndicator.textContent = "🎯 Your turn";
      } else {
        const nextPlayerName =
          this.gameState.players?.[this.gameState.next]?.name ||
          `Player ${this.gameState.next}`;
        this.turnIndicator.textContent = `⏳ ${nextPlayerName}'s turn`;
      }
    } else {
      this.turnIndicator.textContent = "⏳ Waiting for opponent...";
    }

    // Update board
    this.updateBoard();
  }

  updateBoard() {
    this.cells.forEach((cell, index) => {
      const value = this.gameState.board[index];
      cell.textContent = value;
      cell.className = "cell";

      if (value === "X") {
        cell.classList.add("x");
      } else if (value === "O") {
        cell.classList.add("o");
      }

      // Disable cells if game is finished or not player's turn
      const canMove =
        this.gameState.status === "playing" &&
        this.gameState.next === this.playerRole &&
        !value;

      if (!canMove) {
        cell.classList.add("disabled");
      }
    });
  }

  makeMove(cellIndex) {
    if (!this.ws || !this.isConnected) {
      this.showToast("Not connected to server", "error");
      return;
    }

    if (!this.gameState || this.gameState.status !== "playing") {
      this.showToast("Game is not active", "error");
      return;
    }

    if (this.gameState.next !== this.playerRole) {
      this.showToast("Not your turn", "warning");
      return;
    }

    if (this.gameState.board[cellIndex]) {
      this.showToast("Cell already taken", "warning");
      return;
    }

    this.ws.send(
      JSON.stringify({
        type: "move",
        cell: cellIndex,
      })
    );
  }

  resign() {
    if (!this.ws || !this.isConnected) {
      this.showToast("Not connected to server", "error");
      return;
    }

    if (confirm("Are you sure you want to resign?")) {
      this.ws.send(JSON.stringify({ type: "resign" }));
    }
  }

  cancelMatchmaking() {
    if (this.ws) {
      this.ws.close();
    }
    this.backToMenu();
  }

  backToMenu() {
    if (this.ws) {
      this.ws.close();
    }

    this.ws = null;
    this.gameID = "";
    this.playerRole = "";
    this.gameState = null;
    this.isConnected = false;

    this.updateConnectionStatus(false);
    this.showScreen("setup");
  }

  updateConnectionStatus(connected) {
    if (connected) {
      this.statusIndicator.classList.add("online");
      this.statusText.textContent = "Connected";
    } else {
      this.statusIndicator.classList.remove("online");
      this.statusText.textContent = "Disconnected";
    }
  }

  showToast(message, type = "info") {
    const toast = document.createElement("div");
    toast.className = `toast ${type}`;
    toast.textContent = message;

    this.toastContainer.appendChild(toast);

    setTimeout(() => {
      toast.style.animation = "slideIn 0.3s ease reverse";
      setTimeout(() => {
        if (toast.parentNode) {
          toast.parentNode.removeChild(toast);
        }
      }, 300);
    }, 3000);
  }
}

// Initialize the game when the page loads
document.addEventListener("DOMContentLoaded", () => {
  new TicTacToeGame();
});
