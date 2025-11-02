import { useState } from 'react';
import './LoginPage.css'; // We can reuse the login page styles

// Make sure this is your WSL IP address!
const API_URL = 'http://172.27.244.70:8080'; // <-- Use your WSL IP

function SetupPage({ auth, onSetupSuccess }) {
  const [newUsername, setNewUsername] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setMessage('');

    if (!newUsername || !newPassword) {
      setError('New username and password are required.');
      return;
    }

    try {
      const response = await fetch(`${API_URL}/user/setup-account`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${auth.token}`, // We are already logged in
        },
        body: JSON.stringify({ newUsername, newPassword }),
      });
      
      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.message || data || 'Setup failed');
      }

      // Success!
      setMessage(data.message);
      // Log the user out so they can log in with new credentials
      setTimeout(onSetupSuccess, 3000); 

    } catch (err) {
      console.error('Setup error:', err);
      setError(`Setup failed: ${err.message}`);
    }
  };

  return (
    <div className="login-container">
      <form className="login-form" onSubmit={handleSubmit}>
        <h1>Complete Your Account Setup</h1>
        <p>Please set a new username and password.</p>
        
        {error && <div className="login-error">{error}</div>}
        {message && <div className="login-success">{message}</div>}
        
        <div className="input-group">
          <label htmlFor="newUsername">New Username</label>
          <input
            id="newUsername"
            type="text"
            value={newUsername}
            onChange={(e) => setNewUsername(e.target.value)}
          />
        </div>
        <div className="input-group">
          <label htmlFor="newPassword">New Password</label>
          <input
            id="newPassword"
            type="password"
            value={newPassword}
            onChange={(e) => setNewPassword(e.target.value)}
          />
        </div>
        <button type="submit" className="login-button">Save and Complete Setup</button>
      </form>
    </div>
  );
}

export default SetupPage;
