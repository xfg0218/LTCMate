// Each test owns its policy; an exception cannot leak to another test.
function createErrorPolicy(allowInvalidLogin = false) {
  let invalidLoginRemaining = allowInvalidLogin === true ? 1 : 0;
  // Track URLs whose console.error network diagnostic should be suppressed.
  // Chromium emits a zero-argument console message for every allowed HTTP error;
  // we correlate exactly once per URL so real JS console.error calls still fail.
  const allowedConsoleURLs = new Set();
  return {
    response(method, url, status) {
      if (status < 400) return;
      const pathname = new URL(url, 'http://localhost').pathname;
      if (invalidLoginRemaining === 1 && method === 'POST' && pathname === '/api/auth/login' && status === 401) {
        invalidLoginRemaining = 0;
        allowedConsoleURLs.add(url);
        return;
      }
      // GET 404：可选子资源尚未创建（如项目空间未开通），前端已优雅降级。
      if (method === 'GET' && status === 404) {
        allowedConsoleURLs.add(url);
        return;
      }
      // GET 401：登出后组件在路由守卫重定向前短暂触发的请求，属正常流程。
      if (method === 'GET' && status === 401) {
        allowedConsoleURLs.add(url);
        return;
      }
      return `HTTP ${status} ${method} ${url}`;
    },
    console(type, text, url, argumentCount) {
      if (type !== 'error') return;
      // Chromium emits a zero-argument network diagnostic for the SAME allowed
      // response. It is not a JavaScript console.error call. Correlate exactly
      // once with that response; actual console.error calls always fail.
      if (url && allowedConsoleURLs.has(url) && argumentCount === 0) {
        allowedConsoleURLs.delete(url);
        return;
      }
      return `console.error: ${text} (${url})`;
    },
  };
}

module.exports = { createErrorPolicy };
