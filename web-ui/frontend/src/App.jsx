import React, { useState, useEffect, useRef } from 'react';
import axios from 'axios';
import ReactMarkdown from 'react-markdown';
import './styles/App.css';

const API_BASE_URL = 'http://localhost:8080/api';

function App() {
  const [messages, setMessages] = useState([]);
  const [inputMessage, setInputMessage] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [services, setServices] = useState([]);
  const [showWelcome, setShowWelcome] = useState(true);
  const messagesEndRef = useRef(null);

  const exampleQueries = [
    "Where can I get employee info?",
    "How do I get department statistics?",
    "Which service handles salary history?",
    "Show me APIs for calculating bonuses"
  ];

  useEffect(() => {
    fetchServices();
    // Add welcome message
    setMessages([{
      type: 'assistant',
      content: "👋 Hello! I'm your API Discovery Assistant. I can help you find the right APIs across all our microservices. Try asking me something like:\n\n- Where can I get employee information?\n- How do I retrieve department statistics?\n- Which service handles payroll data?",
      timestamp: new Date()
    }]);
  }, []);

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  const fetchServices = async () => {
    try {
      const response = await axios.get(`${API_BASE_URL}/services`);
      setServices(response.data);
    } catch (error) {
      console.error('Failed to fetch services:', error);
    }
  };

  const sendMessage = async (message = inputMessage) => {
    if (!message.trim()) return;

    const userMessage = {
      type: 'user',
      content: message,
      timestamp: new Date()
    };

    setMessages(prev => [...prev, userMessage]);
    setInputMessage('');
    setIsLoading(true);
    setShowWelcome(false);

    try {
      const response = await axios.post(`${API_BASE_URL}/chat`, {
        message: message
      });

      const assistantMessage = {
        type: 'assistant',
        content: response.data.response,
        timestamp: new Date(response.data.timestamp)
      };

      setMessages(prev => [...prev, assistantMessage]);
    } catch (error) {
      console.error('Error sending message:', error);
      const errorMessage = {
        type: 'error',
        content: 'Sorry, I encountered an error processing your request. Please try again.',
        timestamp: new Date()
      };
      setMessages(prev => [...prev, errorMessage]);
    } finally {
      setIsLoading(false);
    }
  };

  const handleKeyPress = (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  };

  const handleExampleClick = (query) => {
    setInputMessage(query);
    sendMessage(query);
  };

  return (
    <div className="app">
      {/* Header */}
      <header className="header">
        <div className="header-content">
          <div className="header-left">
            <div className="logo">
              <svg width="32" height="32" viewBox="0 0 32 32" fill="none">
                <rect width="32" height="32" rx="8" fill="url(#gradient)"/>
                <path d="M16 8L24 16L16 24L8 16L16 8Z" fill="white"/>
                <defs>
                  <linearGradient id="gradient" x1="0" y1="0" x2="32" y2="32">
                    <stop offset="0%" stopColor="#667eea"/>
                    <stop offset="100%" stopColor="#764ba2"/>
                  </linearGradient>
                </defs>
              </svg>
            </div>
            <div>
              <h1 className="header-title">API Discovery Assistant</h1>
              <p className="header-subtitle">Find the right APIs across your microservices</p>
            </div>
          </div>
          <div className="header-right">
            <div className="services-badge">
              <span className="services-count">{services.length}</span>
              <span className="services-label">Services Loaded</span>
            </div>
          </div>
        </div>
      </header>

      {/* Main Chat Area */}
      <div className="chat-container">
        <div className="messages-container">
          {showWelcome && messages.length === 1 && (
            <div className="welcome-section">
              <h2>👋 Welcome to API Discovery</h2>
              <p>I can help you find APIs across these services:</p>
              <div className="services-grid">
                {services.map((service, idx) => (
                  <div key={idx} className="service-card">
                    <h3>{service.name}</h3>
                    <p>{service.description}</p>
                    <div className="service-meta">
                      <span className="service-url">{service.baseUrl}</span>
                    </div>
                  </div>
                ))}
              </div>
              <div className="examples-section">
                <h3>Try these examples:</h3>
                <div className="examples-grid">
                  {exampleQueries.map((query, idx) => (
                    <button
                      key={idx}
                      className="example-button"
                      onClick={() => handleExampleClick(query)}
                    >
                      {query}
                    </button>
                  ))}
                </div>
              </div>
            </div>
          )}

          {messages.map((message, idx) => (
            <div
              key={idx}
              className={`message ${message.type === 'user' ? 'message-user' : 'message-assistant'}`}
            >
              <div className="message-avatar">
                {message.type === 'user' ? '👤' : '🤖'}
              </div>
              <div className="message-content">
                <div className="message-header">
                  <span className="message-sender">
                    {message.type === 'user' ? 'You' : 'API Assistant'}
                  </span>
                  <span className="message-time">
                    {message.timestamp.toLocaleTimeString([], { 
                      hour: '2-digit', 
                      minute: '2-digit' 
                    })}
                  </span>
                </div>
                <div className="message-text">
                  {message.type === 'assistant' ? (
                    <ReactMarkdown>{message.content}</ReactMarkdown>
                  ) : (
                    <p>{message.content}</p>
                  )}
                </div>
              </div>
            </div>
          ))}

          {isLoading && (
            <div className="message message-assistant">
              <div className="message-avatar">🤖</div>
              <div className="message-content">
                <div className="message-header">
                  <span className="message-sender">API Assistant</span>
                </div>
                <div className="message-text">
                  <div className="typing-indicator">
                    <span></span>
                    <span></span>
                    <span></span>
                  </div>
                </div>
              </div>
            </div>
          )}

          <div ref={messagesEndRef} />
        </div>

        {/* Input Area */}
        <div className="input-container">
          <div className="input-wrapper">
            <textarea
              className="message-input"
              placeholder="Ask me about APIs... (e.g., 'Where can I get employee info?')"
              value={inputMessage}
              onChange={(e) => setInputMessage(e.target.value)}
              onKeyPress={handleKeyPress}
              rows="1"
              disabled={isLoading}
            />
            <button
              className="send-button"
              onClick={() => sendMessage()}
              disabled={!inputMessage.trim() || isLoading}
            >
              <svg width="20" height="20" viewBox="0 0 20 20" fill="none">
                <path
                  d="M2 10L18 2L10 18L8 11L2 10Z"
                  fill="currentColor"
                />
              </svg>
            </button>
          </div>
          <div className="input-hint">
            Press Enter to send • Shift+Enter for new line
          </div>
        </div>
      </div>
    </div>
  );
}

export default App;
