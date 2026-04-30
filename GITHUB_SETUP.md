# GitHub 推送操作指南

## 前置准备

### 1. 安装 Git（如果未安装）

**Windows 系统：**
1. 访问 https://git-scm.com/download/win
2. 下载并安装 Git for Windows
3. 安装完成后，打开新的 PowerShell 或 CMD 窗口

**验证安装：**
```bash
git --version
```

### 2. 创建 GitHub 仓库

1. 访问 https://github.com/new
2. 填写仓库信息：
   - Repository name: `cc-platform` 或 `cc-distribution-platform`
   - Description: `CC分销平台 - 基于Golang + Next.js的分销系统`
   - 选择 Public 或 Private
   - **不要** 勾选 "Add a README file"（我们已有README）
3. 点击 "Create repository"
4. 复制仓库地址，格式为：`https://github.com/你的用户名/cc-platform.git`

## 推送代码到 GitHub

打开 PowerShell，执行以下命令：

```bash
# 1. 进入项目目录
cd e:\柯达\code5-codebuddy-cn

# 2. 初始化 Git 仓库
git init

# 3. 添加所有文件
git add .

# 4. 提交代码
git commit -m "Initial commit: CC分销平台完整代码

- 后端：Golang + Gin Framework
- 前端：Next.js 14 + TypeScript
- 数据库：MySQL
- 功能：用户管理、充值支付、众筹晋级、佣金资金池、押金任务、提现审核、后台管理
"

# 5. 添加远程仓库（替换为你的仓库地址）
git remote add origin https://github.com/你的用户名/cc-platform.git

# 6. 推送到 GitHub
git branch -M main
git push -u origin main
```

## 首次推送可能需要认证

如果使用 HTTPS 方式推送，GitHub 会要求认证：

### 方式一：使用 GitHub CLI（推荐）

```bash
# 安装 GitHub CLI
winget install GitHub.cli

# 登录 GitHub
gh auth login

# 然后重新执行推送
git push -u origin main
```

### 方式二：使用 Personal Access Token

1. 访问 https://github.com/settings/tokens
2. 点击 "Generate new token (classic)"
3. 勾选权限：`repo`, `workflow`
4. 生成并复制 Token
5. 推送时，用户名输入你的 GitHub 用户名，密码输入 Token

### 方式三：使用 SSH（推荐长期使用）

```bash
# 1. 生成 SSH 密钥
ssh-keygen -t ed25519 -C "your_email@example.com"

# 2. 启动 SSH 代理
Start-Service ssh-agent

# 3. 添加密钥
ssh-add $HOME\.ssh\id_ed25519

# 4. 查看公钥并添加到 GitHub
cat $HOME\.ssh\id_ed25519.pub
# 复制输出内容，添加到 https://github.com/settings/keys

# 5. 修改远程仓库地址为 SSH 格式
git remote set-url origin git@github.com:你的用户名/cc-platform.git

# 6. 推送
git push -u origin main
```

## 推送完成后的操作

### 1. 完善 GitHub 仓库信息

- 在仓库页面添加 Topics：`golang`, `nextjs`, `distribution-platform`, `mysql`, `typescript`
- 添加 License（如果需要）

### 2. 创建 Release（可选）

```bash
# 打标签
git tag -a v1.0.0 -m "CC分销平台 v1.0.0 初始版本"

# 推送标签
git push origin v1.0.0
```

### 3. 配置 GitHub Actions（可选）

如需自动化 CI/CD，可以创建 `.github/workflows/ci.yml`

## 常见问题

### Q: 推送时提示 "branch main already exists"
```bash
git push -u origin main --force
```

### Q: 提示 "remote origin already exists"
```bash
# 先删除旧的 remote
git remote remove origin
# 再添加新的
git remote add origin https://github.com/你的用户名/cc-platform.git
```

### Q: 文件太大无法推送
```bash
# 检查大文件
git rev-list --objects --all | git cat-file --batch-check='%(objecttype) %(objectsize) %(rest)' | sort -k2 -n -r | head -20

# 如果需要，使用 Git LFS
git lfs install
git lfs track "*.sql"
```

### Q: 想排除某些文件
```bash
# 修改 .gitignore 后，清除缓存
git rm -r --cached .
git add .
git commit -m "Update .gitignore"
```

## 项目信息

**仓库名称建议：**
- `cc-platform`
- `cc-distribution`
- `cc-distribution-platform`
- `cc-crowdfunding-platform`

**推荐描述：**
```
CC分销平台 - 基于 Golang + Next.js 的分销众筹系统

功能特性：
- 用户注册/登录/实名认证
- 志愿者/众筹者双模式
- 充值支付与资金拆分
- 众筹晋级（L1-L5）
- 团队管理与位置继承
- 佣金资金池管理
- 押金任务系统
- 提现审核
- 后台管理系统
- 完整的风控机制

技术栈：
- 后端：Golang + Gin Framework
- 前端：Next.js 14 + TypeScript + TailwindCSS
- 数据库：MySQL 8.0+
```
