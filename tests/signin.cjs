module.exports = async function signIn(page, url, username = 'admin', password = process.env.KVR_ADMIN_PASSWORD) {
  await page.goto(url);
  await page.fill('#auth-username', username);
  await page.fill('#auth-password', password);
  await page.click('#auth-submit');
  await page.waitForSelector('#deck-select');
};
