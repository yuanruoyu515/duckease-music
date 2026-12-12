# 创建 Spotify Web API 应用

想在 DuckEase Music 里看 Spotify 歌单，先用有 **Spotify Premium** 的账号创建一个 Spotify 开发者应用。新应用默认是 Personal（个人）档。DuckEase 只需要它的 **Client ID**，Client Secret 留在 Spotify 后台即可。[Spotify 开发者应用说明](https://developer.spotify.com/personal/documentation/web-api/concepts/apps)

## 在 Spotify 后台创建应用

1. 用有 Premium 的 Spotify 账号登录开发者后台，点 **Create app**。[打开 Spotify Developer Dashboard](https://developer.spotify.com/dashboard)
2. **App name** 可以填 `DuckEase Music`，**App description** 可以填 `Sync my Spotify playlists with DuckEase Music`。**Website** 留空即可。
3. 把下面的地址原样填进 **Redirect URI**。如果旁边有 **Add**，点一下。DuckEase 在本机接收授权回调，用的是 `http` 和 `127.0.0.1`。[Spotify 回调地址要求](https://developer.spotify.com/personal/documentation/web-api/concepts/redirect_uri)

   ```text
   http://127.0.0.1:43821/callback
   ```

4. 勾选 **Web API** 和开发者条款，点 **Save**。
5. 在应用概览复制 **Client ID**。如果概览里没显示，点右上角 **Settings** 找。

## 在 DuckEase Music 里连接

打开「设置 → Spotify」，粘贴 Client ID，点「连接」。浏览器打开 Spotify 授权页后，确认当前登录的是你要连接的账号，再点 **Agree**。

回到 DuckEase，在侧边栏的「Spotify 歌单」下打开「Spotify 喜欢的歌曲」。能打开列表就连上了。歌单复制和同步见 [Spotify 歌单使用说明](SPOTIFY.md)。

## 连不上时先看这里

- **连接按钮是灰的。** 回到 Spotify 后台重新复制完整的 Client ID。DuckEase 要求 32 个字符。
- **Spotify 提示回调地址不一致。** 打开应用的 **Basic Information → Edit**，核对协议、端口 `43821` 和末尾的 `/callback`，保存后回 DuckEase 再点「连接」。
- **一直显示「等待浏览器授权」。** 看浏览器还停在哪个域名。如果 Spotify 已跳到 `127.0.0.1`，但页面打不开，确认浏览器、VPN 或代理允许 `127.0.0.1` 走本机直连。然后回 DuckEase 取消旧的尝试，点一次「连接」，在新打开的标签页授权。
- **浏览器收到授权，但 DuckEase 提示无法访问 Spotify。** 应用还要访问 `accounts.spotify.com` 换令牌，再访问 `api.spotify.com` 读取账号。浏览器插件的代理只对浏览器生效。使用 VPN 或按应用分流时，检查 DuckEase 本身是否能通过当前网络访问这两个域名。[Spotify PKCE 授权流程](https://developer.spotify.com/personal/documentation/web-api/concepts/authorization-code-pkce-flow)
- **授权后报 `403`。** 确认创建应用的账号仍有 Premium。如果浏览器里用的是另一个账号，打开应用的 **User Management**，填那个账号的姓名和 Spotify 邮箱，再点 **Add user**。所有者自动有权限，还可以加 5 个账号。[Spotify 用户管理说明](https://developer.spotify.com/personal/documentation/web-api/concepts/user-management)

中国大陆目前不在 Spotify 的开放地区名单里。浏览器能打开授权页时，仍要单独看 DuckEase 能否访问上面两个域名。[Spotify 开放地区](https://support.spotify.com/us/article/where-spotify-is-available/)
