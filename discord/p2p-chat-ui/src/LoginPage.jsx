import { useState } from 'react';
import './LoginPage.css'; 

// Make sure this is your WSL IP address!
const API_URL = 'http://172.27.244.70:8080'; // <-- Use your WSL IP

function LoginPage({ onLoginSuccess }) {
  // ... (rest of the component is unchanged) ...
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');

  const handleLogin = async (e) => {
    e.preventDefault();
    setError(''); 

    try {
      const response = await fetch(`${API_URL}/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password }),
      });

      const data = await response.json(); // Get JSON response regardless of 'ok'

      if (!response.ok) {
        throw new Error(data.message || data || 'Login failed');
      }

      // Login was successful! Pass the full user data up
      // (This data now includes 'token', 'username', 'role', and 'status')
      onLoginSuccess(data);

    } catch (err) {
      console.error('Login error:', err);
      setError(`Login failed: ${err.message}`);
    }
  };

  return (
    <div className="login-container">
      <form className="login-form" onSubmit={handleLogin}>
        <h1>P2P Chat Login</h1>
        <p>Default admin: <b>GarryBeary</b> / <b>adminpass123</b></p>
        
        {error && <div className="login-error">{error}</div>}
        
        <div className="input-group">
          <label htmlFor="username">Username</label>
          <input
            id="username"
            type="text"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
        </div>
        <div className="input-group">
          <label htmlFor="password">Password</label>
          <input
            id="password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </div>
        <button type="submit" className="login-button">Login</button>
      </form>
    </div>
  );
}

export default LoginPage;
