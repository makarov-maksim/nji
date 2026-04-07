FROM node:{{.NodeVersion}}-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json* yarn.lock* pnpm-lock.yaml* ./
RUN \
  if [ -f yarn.lock ]; then yarn install --frozen-lockfile; \
  elif [ -f pnpm-lock.yaml ]; then corepack enable pnpm && pnpm install --frozen-lockfile; \
  elif [ -f package-lock.json ]; then npm ci; \
  else npm install; \
  fi

FROM node:{{.NodeVersion}}-alpine AS builder
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
{{range .BuildEnvArgs}}ENV {{.Key}}={{.Value}}
{{end}}

# Inject standalone output if not already configured
RUN if ! grep -q "output.*standalone" next.config.* 2>/dev/null; then \
      if [ -f next.config.js ]; then \
        sed -i 's/module.exports\s*=/const _origConfig =/' next.config.js && \
        echo 'module.exports = { ..._origConfig, output: "standalone" };' >> next.config.js; \
      elif [ -f next.config.mjs ]; then \
        sed -i 's/export default/const _origConfig =/' next.config.mjs && \
        echo 'export default { ..._origConfig, output: "standalone" };' >> next.config.mjs; \
      elif [ -f next.config.ts ]; then \
        sed -i 's/export default/const _origConfig =/' next.config.ts && \
        echo 'export default { ..._origConfig, output: "standalone" };' >> next.config.ts; \
      else \
        echo 'module.exports = { output: "standalone" };' > next.config.js; \
      fi; \
    fi

RUN {{.BuildCommand}}

FROM node:{{.NodeVersion}}-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production
RUN addgroup --system --gid 1001 nodejs && \
    adduser --system --uid 1001 nextjs
COPY --from=builder /app/public ./public
COPY --from=builder --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/.next/static ./.next/static
USER nextjs
EXPOSE {{.Port}}
ENV PORT={{.Port}}
CMD ["node", "server.js"]
