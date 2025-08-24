package auth

import (
	"html/template"
)

// LoginPageTemplate is the terminal-themed login page
var LoginPageTemplate = template.Must(template.New("login").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Forge Utah Foundation - Authentication Portal</title>
    <style>
        @import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;700&display=swap');
        
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'JetBrains Mono', 'Courier New', monospace;
            background: #0a0e0f;
            color: #00ff41;
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            overflow: hidden;
            position: relative;
        }
        
        /* Scanlines effect */
        body::before {
            content: "";
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: linear-gradient(
                rgba(18, 16, 16, 0) 50%,
                rgba(0, 0, 0, 0.25) 50%
            );
            background-size: 100% 2px;
            z-index: 1;
            pointer-events: none;
            animation: scanlines 8s linear infinite;
        }
        
        @keyframes scanlines {
            0% { background-position: 0 0; }
            100% { background-position: 0 10px; }
        }
        
        /* Matrix rain background */
        .matrix-bg {
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            opacity: 0.1;
            z-index: 0;
            overflow: hidden;
        }
        
        .matrix-column {
            position: absolute;
            top: -100%;
            font-size: 14px;
            line-height: 20px;
            animation: matrix-fall linear infinite;
            color: #00ff41;
            text-shadow: 0 0 5px #00ff41;
        }
        
        @keyframes matrix-fall {
            to { transform: translateY(200vh); }
        }
        
        .terminal-container {
            background: linear-gradient(135deg, #0f1419 0%, #1a1f29 100%);
            border: 2px solid #00ff41;
            border-radius: 8px;
            padding: 0;
            width: 90%;
            max-width: 500px;
            box-shadow: 
                0 0 40px rgba(0, 255, 65, 0.5),
                inset 0 0 20px rgba(0, 255, 65, 0.1);
            position: relative;
            z-index: 2;
            animation: terminal-glow 2s ease-in-out infinite alternate;
        }
        
        @keyframes terminal-glow {
            from { box-shadow: 0 0 40px rgba(0, 255, 65, 0.5), inset 0 0 20px rgba(0, 255, 65, 0.1); }
            to { box-shadow: 0 0 60px rgba(0, 255, 65, 0.7), inset 0 0 30px rgba(0, 255, 65, 0.2); }
        }
        
        .terminal-header {
            background: #00ff41;
            color: #0a0e0f;
            padding: 8px 15px;
            display: flex;
            align-items: center;
            gap: 10px;
            font-size: 14px;
            font-weight: bold;
            border-radius: 6px 6px 0 0;
        }
        
        .terminal-buttons {
            display: flex;
            gap: 6px;
        }
        
        .terminal-button {
            width: 12px;
            height: 12px;
            border-radius: 50%;
            background: #0a0e0f;
        }
        
        .terminal-button.red { background: #ff5f56; }
        .terminal-button.yellow { background: #ffbd2e; }
        .terminal-button.green { background: #27c93f; }
        
        .terminal-body {
            padding: 40px 30px;
        }
        
        .ascii-logo {
            text-align: center;
            margin-bottom: 30px;
            font-size: 10px;
            line-height: 1.2;
            color: #00ff41;
            text-shadow: 0 0 10px #00ff41;
            animation: flicker 3s infinite;
        }
        
        @keyframes flicker {
            0%, 100% { opacity: 1; }
            92% { opacity: 0.9; }
            95% { opacity: 0.7; }
            97% { opacity: 1; }
        }
        
        h1 {
            text-align: center;
            font-size: 24px;
            margin-bottom: 10px;
            text-transform: uppercase;
            letter-spacing: 3px;
            animation: type-text 2s steps(20);
            overflow: hidden;
            white-space: nowrap;
            border-right: 3px solid #00ff41;
            animation: type-text 2s steps(20) forwards, blink-cursor 0.8s infinite;
        }
        
        @keyframes type-text {
            from { width: 0; }
            to { width: 100%; }
        }
        
        @keyframes blink-cursor {
            50% { border-right-color: transparent; }
        }
        
        .subtitle {
            text-align: center;
            color: #00ff41;
            opacity: 0.7;
            margin-bottom: 40px;
            font-size: 12px;
            animation: fade-in 1s ease-in 1s forwards;
            opacity: 0;
        }
        
        @keyframes fade-in {
            to { opacity: 0.7; }
        }
        
        .terminal-prompt {
            margin-bottom: 30px;
            padding: 15px;
            background: rgba(0, 0, 0, 0.5);
            border: 1px solid #00ff41;
            border-radius: 4px;
            font-size: 12px;
            position: relative;
            overflow: hidden;
        }
        
        .terminal-prompt::before {
            content: "$ ";
            color: #00ff41;
        }
        
        .typing-text {
            display: inline;
            animation: typing 2s steps(40) infinite;
        }
        
        @keyframes typing {
            0%, 100% { width: 0; }
            50% { width: 100%; }
        }
        
        .login-button {
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 15px;
            width: 100%;
            padding: 15px 20px;
            background: linear-gradient(135deg, #4a148c 0%, #7b1fa2 100%);
            color: white;
            border: 2px solid #00ff41;
            border-radius: 4px;
            font-size: 16px;
            font-weight: bold;
            cursor: pointer;
            text-decoration: none;
            transition: all 0.3s ease;
            font-family: inherit;
            text-transform: uppercase;
            letter-spacing: 1px;
            position: relative;
            overflow: hidden;
        }
        
        .login-button::before {
            content: "";
            position: absolute;
            top: 0;
            left: -100%;
            width: 100%;
            height: 100%;
            background: linear-gradient(90deg, transparent, rgba(0, 255, 65, 0.4), transparent);
            transition: left 0.5s;
        }
        
        .login-button:hover::before {
            left: 100%;
        }
        
        .login-button:hover {
            transform: translateY(-2px);
            box-shadow: 
                0 10px 30px rgba(0, 255, 65, 0.3),
                0 0 30px rgba(123, 31, 162, 0.5);
            background: linear-gradient(135deg, #6a1b9a 0%, #8e24aa 100%);
        }
        
        .slack-logo {
            width: 24px;
            height: 24px;
        }
        
        .status-line {
            margin-top: 30px;
            padding-top: 20px;
            border-top: 1px solid rgba(0, 255, 65, 0.3);
            text-align: center;
            font-size: 10px;
            color: #00ff41;
            opacity: 0.5;
        }
        
        .blink {
            animation: blink 1s infinite;
        }
        
        @keyframes blink {
            50% { opacity: 0; }
        }
        
        /* Loading animation */
        .loading-text {
            display: none;
            text-align: center;
            margin-top: 20px;
            color: #00ff41;
            font-size: 12px;
        }
        
        .loading-text.active {
            display: block;
            animation: pulse 1s infinite;
        }
        
        @keyframes pulse {
            50% { opacity: 0.5; }
        }
    </style>
</head>
<body>
    <!-- Matrix rain background -->
    <div class="matrix-bg" id="matrix"></div>
    
    <div class="terminal-container">
        <div class="terminal-header">
            <div class="terminal-buttons">
                <div class="terminal-button red"></div>
                <div class="terminal-button yellow"></div>
                <div class="terminal-button green"></div>
            </div>
            <span>FORGE_AUTH_TERMINAL_v1.0</span>
        </div>
        
        <div class="terminal-body">
            <div class="ascii-logo">
<pre>
 ███████╗ ██████╗ ██████╗  ██████╗ ███████╗
 ██╔════╝██╔═══██╗██╔══██╗██╔════╝ ██╔════╝
 █████╗  ██║   ██║██████╔╝██║  ███╗█████╗  
 ██╔══╝  ██║   ██║██╔══██╗██║   ██║██╔══╝  
 ██║     ╚██████╔╝██║  ██║╚██████╔╝███████╗
 ╚═╝      ╚═════╝ ╚═╝  ╚═╝ ╚═════╝ ╚══════╝
</pre>
            </div>
            
            <h1>AUTHENTICATION PORTAL</h1>
            <p class="subtitle">FORGE UTAH FOUNDATION</p>
            {{if .AppName}}
            <p class="subtitle" style="color: #ffc107; margin-top: -20px; font-size: 14px;">Authenticating for: {{.AppName}}</p>
            {{end}}
            
            <div class="terminal-prompt">
                <span class="typing-text">Initializing secure connection...</span>
                <span class="blink">_</span>
            </div>
            
            <a href="{{.AuthURL}}" class="login-button" onclick="showLoading()">
                <svg class="slack-logo" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M5.042 15.165a2.528 2.528 0 0 1-2.52 2.523A2.528 2.528 0 0 1 0 15.165a2.527 2.527 0 0 1 2.522-2.52h2.52v2.52zM6.313 15.165a2.527 2.527 0 0 1 2.521-2.52 2.527 2.527 0 0 1 2.521 2.52v6.313A2.528 2.528 0 0 1 8.834 24a2.528 2.528 0 0 1-2.521-2.522v-6.313zM8.834 5.042a2.528 2.528 0 0 1-2.521-2.52A2.528 2.528 0 0 1 8.834 0a2.528 2.528 0 0 1 2.521 2.522v2.52H8.834zM8.834 6.313a2.528 2.528 0 0 1 2.521 2.521 2.528 2.528 0 0 1-2.521 2.521H2.522A2.528 2.528 0 0 1 0 8.834a2.528 2.528 0 0 1 2.522-2.521h6.312zM18.956 8.834a2.528 2.528 0 0 1 2.522-2.521A2.528 2.528 0 0 1 24 8.834a2.528 2.528 0 0 1-2.522 2.521h-2.522V8.834zM17.688 8.834a2.528 2.528 0 0 1-2.523 2.521 2.527 2.527 0 0 1-2.52-2.521V2.522A2.527 2.527 0 0 1 15.165 0a2.528 2.528 0 0 1 2.523 2.522v6.312zM15.165 18.956a2.528 2.528 0 0 1 2.523 2.522A2.528 2.528 0 0 1 15.165 24a2.527 2.527 0 0 1-2.52-2.522v-2.522h2.52zM15.165 17.688a2.527 2.527 0 0 1-2.52-2.523 2.526 2.526 0 0 1 2.52-2.52h6.313A2.527 2.527 0 0 1 24 15.165a2.528 2.528 0 0 1-2.522 2.523h-6.313z"/>
                </svg>
                Login with Slack
            </a>
            
            <div class="loading-text" id="loading">
                <span>AUTHENTICATING</span>
                <span class="blink">...</span>
            </div>
            
            <div class="status-line">
                <span>STATUS: READY</span> | 
                <span>SECURITY: ENABLED</span> | 
                <span>CONNECTION: SECURE</span>
            </div>
        </div>
    </div>
    
    <script>
        // Matrix rain effect
        function createMatrixRain() {
            const matrix = document.getElementById('matrix');
            const columns = Math.floor(window.innerWidth / 20);
            
            for (let i = 0; i < columns; i++) {
                const column = document.createElement('div');
                column.className = 'matrix-column';
                column.style.left = i * 20 + 'px';
                column.style.animationDuration = Math.random() * 10 + 5 + 's';
                column.style.animationDelay = Math.random() * 5 + 's';
                
                // Random characters
                let text = '';
                const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789@#$%^&*()_+-=[]{}|;:,.<>?';
                for (let j = 0; j < 100; j++) {
                    text += chars[Math.floor(Math.random() * chars.length)] + '<br>';
                }
                column.innerHTML = text;
                
                matrix.appendChild(column);
            }
        }
        
        createMatrixRain();
        
        // Show loading when login button is clicked
        function showLoading() {
            document.getElementById('loading').classList.add('active');
        }
        
        // Terminal typing effect
        const texts = [
            'Initializing secure connection...',
            'Establishing encrypted tunnel...',
            'Verifying authentication protocols...',
            'System ready for authentication...'
        ];
        let textIndex = 0;
        
        setInterval(() => {
            const typingText = document.querySelector('.typing-text');
            textIndex = (textIndex + 1) % texts.length;
            typingText.textContent = texts[textIndex];
        }, 3000);
    </script>
</body>
</html>
`))

// SuccessPageTemplate is the terminal-themed success page
var SuccessPageTemplate = template.Must(template.New("success").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Authentication Successful - Forge Utah</title>
    <style>
        @import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;700&display=swap');
        
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'JetBrains Mono', 'Courier New', monospace;
            background: #0a0e0f;
            color: #00ff41;
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            position: relative;
        }
        
        /* Scanlines effect */
        body::before {
            content: "";
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: linear-gradient(
                rgba(18, 16, 16, 0) 50%,
                rgba(0, 0, 0, 0.25) 50%
            );
            background-size: 100% 2px;
            z-index: 1;
            pointer-events: none;
        }
        
        .terminal-container {
            background: linear-gradient(135deg, #0f1419 0%, #1a1f29 100%);
            border: 2px solid #00ff41;
            border-radius: 8px;
            padding: 0;
            width: 90%;
            max-width: 500px;
            box-shadow: 
                0 0 40px rgba(0, 255, 65, 0.5),
                inset 0 0 20px rgba(0, 255, 65, 0.1);
            position: relative;
            z-index: 2;
        }
        
        .terminal-header {
            background: #00ff41;
            color: #0a0e0f;
            padding: 8px 15px;
            display: flex;
            align-items: center;
            gap: 10px;
            font-size: 14px;
            font-weight: bold;
            border-radius: 6px 6px 0 0;
        }
        
        .terminal-buttons {
            display: flex;
            gap: 6px;
        }
        
        .terminal-button {
            width: 12px;
            height: 12px;
            border-radius: 50%;
        }
        
        .terminal-button.red { background: #ff5f56; }
        .terminal-button.yellow { background: #ffbd2e; }
        .terminal-button.green { background: #27c93f; }
        
        .terminal-body {
            padding: 40px 30px;
        }
        
        .success-icon {
            text-align: center;
            font-size: 60px;
            margin-bottom: 20px;
            animation: pulse-success 2s infinite;
        }
        
        @keyframes pulse-success {
            0%, 100% { transform: scale(1); }
            50% { transform: scale(1.1); }
        }
        
        h1 {
            text-align: center;
            font-size: 24px;
            margin-bottom: 20px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .user-info {
            background: rgba(0, 0, 0, 0.5);
            border: 1px solid #00ff41;
            border-radius: 4px;
            padding: 15px;
            margin-bottom: 20px;
            font-size: 14px;
        }
        
        .user-info div {
            margin-bottom: 8px;
        }
        
        .user-info span {
            color: #00ff41;
            opacity: 0.7;
        }
        
        .code-container {
            background: rgba(0, 0, 0, 0.7);
            border: 2px dashed #00ff41;
            border-radius: 4px;
            padding: 20px;
            margin: 20px 0;
            text-align: center;
            cursor: pointer;
            transition: all 0.3s ease;
            position: relative;
        }
        
        .code-container:hover {
            background: rgba(0, 255, 65, 0.1);
            box-shadow: 0 0 20px rgba(0, 255, 65, 0.3);
        }
        
        .auth-code {
            font-size: 28px;
            font-weight: bold;
            letter-spacing: 4px;
            color: #00ff41;
            text-shadow: 0 0 10px #00ff41;
        }
        
        .copy-hint {
            font-size: 11px;
            margin-top: 10px;
            opacity: 0.7;
        }
        
        .status {
            text-align: center;
            margin-top: 20px;
            padding: 10px;
            border-radius: 4px;
            font-size: 12px;
        }
        
        .status.auto-sent {
            background: rgba(0, 255, 65, 0.2);
            border: 1px solid #00ff41;
            color: #00ff41;
        }
        
        .status.manual {
            background: rgba(255, 193, 7, 0.2);
            border: 1px solid #ffc107;
            color: #ffc107;
        }
        
        .timer {
            text-align: center;
            margin-top: 20px;
            font-size: 11px;
            opacity: 0.7;
        }
        
        .close-hint {
            text-align: center;
            margin-top: 30px;
            font-size: 12px;
            opacity: 0.5;
        }
    </style>
</head>
<body>
    <div class="terminal-container">
        <div class="terminal-header">
            <div class="terminal-buttons">
                <div class="terminal-button red"></div>
                <div class="terminal-button yellow"></div>
                <div class="terminal-button green"></div>
            </div>
            <span>AUTHENTICATION_SUCCESS</span>
        </div>
        
        <div class="terminal-body">
            <div class="success-icon">✓</div>
            
            <h1>ACCESS GRANTED</h1>
            {{if .AppName}}
            <p style="color: #ffc107; font-size: 14px; margin-top: -10px; margin-bottom: 20px;">{{.AppName}}</p>
            {{end}}
            
            <div class="user-info">
                <div><span>USER:</span> {{.User.Name}}</div>
                <div><span>EMAIL:</span> {{.User.Email}}</div>
                <div><span>WORKSPACE:</span> {{.User.WorkspaceID}}</div>
            </div>
            
            {{if .LocalSuccess}}
            <div class="status auto-sent">
                ✓ AUTHENTICATION CODE TRANSMITTED TO TERMINAL
            </div>
            {{else}}
            <div class="status manual">
                ⚠ MANUAL CODE ENTRY REQUIRED
            </div>
            
            <div class="code-container" onclick="copyCode()">
                <div class="auth-code" id="authCode">{{.Code}}</div>
                <div class="copy-hint" id="copyHint">[ CLICK TO COPY ]</div>
            </div>
            {{end}}
            
            {{if .ShowTokens}}
            <div style="background: rgba(0, 0, 0, 0.5); border: 1px solid #00ff41; border-radius: 4px; padding: 15px; margin-top: 20px; font-size: 11px;">
                <div style="color: #00ff41; opacity: 0.7; margin-bottom: 10px;">JWT ACCESS TOKEN:</div>
                <div style="word-break: break-all; font-family: monospace; color: #00ff41; opacity: 0.9; cursor: pointer;" onclick="copyToken('access')" id="accessToken">{{.AccessToken}}</div>
            </div>
            {{end}}
            
            <div class="timer">
                SESSION EXPIRES IN: <span id="timer">5:00</span>
            </div>
            
            <div class="close-hint">
                This window can be closed after authentication is complete.
            </div>
        </div>
    </div>
    
    <script>
        // Copy code functionality
        function copyCode() {
            const code = document.getElementById('authCode').innerText;
            navigator.clipboard.writeText(code).then(() => {
                document.getElementById('copyHint').innerText = '[ ✓ COPIED TO CLIPBOARD ]';
                setTimeout(() => {
                    document.getElementById('copyHint').innerText = '[ CLICK TO COPY ]';
                }, 2000);
            });
        }
        
        // Copy token functionality
        function copyToken(type) {
            const token = document.getElementById(type + 'Token').innerText;
            navigator.clipboard.writeText(token).then(() => {
                const el = document.getElementById(type + 'Token');
                const originalText = el.innerText;
                el.innerText = '✓ COPIED!';
                setTimeout(() => {
                    el.innerText = originalText;
                }, 2000);
            });
        }
        
        // Countdown timer
        let seconds = 300; // 5 minutes
        const timerElement = document.getElementById('timer');
        
        setInterval(() => {
            if (seconds > 0) {
                seconds--;
                const minutes = Math.floor(seconds / 60);
                const secs = seconds % 60;
                timerElement.textContent = minutes + ':' + (secs < 10 ? '0' : '') + secs;
            } else {
                timerElement.textContent = 'EXPIRED';
            }
        }, 1000);
    </script>
</body>
</html>
`))

// ErrorPageTemplate is the terminal-themed error page
var ErrorPageTemplate = template.Must(template.New("error").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Authentication Error - Forge Utah</title>
    <style>
        @import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;700&display=swap');
        
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'JetBrains Mono', 'Courier New', monospace;
            background: #0a0e0f;
            color: #ff3333;
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            position: relative;
        }
        
        /* Scanlines effect */
        body::before {
            content: "";
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: linear-gradient(
                rgba(18, 16, 16, 0) 50%,
                rgba(0, 0, 0, 0.25) 50%
            );
            background-size: 100% 2px;
            z-index: 1;
            pointer-events: none;
        }
        
        .terminal-container {
            background: linear-gradient(135deg, #1a0f0f 0%, #291a1a 100%);
            border: 2px solid #ff3333;
            border-radius: 8px;
            padding: 0;
            width: 90%;
            max-width: 500px;
            box-shadow: 
                0 0 40px rgba(255, 51, 51, 0.5),
                inset 0 0 20px rgba(255, 51, 51, 0.1);
            position: relative;
            z-index: 2;
            animation: error-shake 0.5s;
        }
        
        @keyframes error-shake {
            0%, 100% { transform: translateX(0); }
            25% { transform: translateX(-10px); }
            75% { transform: translateX(10px); }
        }
        
        .terminal-header {
            background: #ff3333;
            color: #0a0e0f;
            padding: 8px 15px;
            display: flex;
            align-items: center;
            gap: 10px;
            font-size: 14px;
            font-weight: bold;
            border-radius: 6px 6px 0 0;
        }
        
        .terminal-buttons {
            display: flex;
            gap: 6px;
        }
        
        .terminal-button {
            width: 12px;
            height: 12px;
            border-radius: 50%;
        }
        
        .terminal-button.red { background: #ff5f56; }
        .terminal-button.yellow { background: #ffbd2e; }
        .terminal-button.green { background: #27c93f; }
        
        .terminal-body {
            padding: 40px 30px;
        }
        
        .error-icon {
            text-align: center;
            font-size: 60px;
            margin-bottom: 20px;
            animation: pulse-error 1s infinite;
        }
        
        @keyframes pulse-error {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.5; }
        }
        
        h1 {
            text-align: center;
            font-size: 24px;
            margin-bottom: 20px;
            text-transform: uppercase;
            letter-spacing: 2px;
        }
        
        .error-message {
            background: rgba(255, 51, 51, 0.1);
            border: 1px solid #ff3333;
            border-radius: 4px;
            padding: 15px;
            margin-bottom: 30px;
            font-size: 14px;
            text-align: center;
        }
        
        .retry-button {
            display: block;
            width: 100%;
            padding: 15px;
            background: rgba(255, 51, 51, 0.2);
            color: #ff3333;
            border: 2px solid #ff3333;
            border-radius: 4px;
            font-size: 14px;
            font-weight: bold;
            cursor: pointer;
            text-decoration: none;
            text-align: center;
            text-transform: uppercase;
            letter-spacing: 1px;
            transition: all 0.3s ease;
            font-family: inherit;
        }
        
        .retry-button:hover {
            background: #ff3333;
            color: #0a0e0f;
            box-shadow: 0 0 20px rgba(255, 51, 51, 0.5);
        }
        
        .help-text {
            text-align: center;
            margin-top: 20px;
            font-size: 12px;
            opacity: 0.7;
        }
    </style>
</head>
<body>
    <div class="terminal-container">
        <div class="terminal-header">
            <div class="terminal-buttons">
                <div class="terminal-button red"></div>
                <div class="terminal-button yellow"></div>
                <div class="terminal-button green"></div>
            </div>
            <span>AUTHENTICATION_ERROR</span>
        </div>
        
        <div class="terminal-body">
            <div class="error-icon">✗</div>
            
            <h1>ACCESS DENIED</h1>
            
            <div class="error-message">
                {{.}}
            </div>
            
            <a href="javascript:history.back()" class="retry-button">
                RETRY AUTHENTICATION
            </a>
            
            <div class="help-text">
                Please return to your terminal and try again.
            </div>
        </div>
    </div>
</body>
</html>
`))