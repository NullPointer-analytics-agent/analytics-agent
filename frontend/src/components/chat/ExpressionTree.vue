<script setup lang="ts">
import { computed } from 'vue'

interface ExpressionTreeNode {
  kind: 'operator' | 'operand'
  label: string
  children?: ExpressionTreeNode[]
  // Для операнда-сравнения: «переменная  оператор  значение» (порядок зависит от записи в формуле)
  parts?: { left: string; op: string; right: string; variableOnLeft: boolean }
}

const props = defineProps<{
  node: ExpressionTreeNode | null
}>()

const operatorHints: Record<string, string> = {
  AND: 'И — должны выполняться все вложенные условия',
  OR: 'ИЛИ — достаточно любого из вложенных условий',
  NOT: 'НЕ — вложенное условие не должно выполняться',
}

const operatorClass = computed(() =>
  props.node?.kind === 'operator' ? `tree-op-${props.node.label.toLowerCase()}` : '',
)
const operatorHint = computed(() =>
  props.node?.kind === 'operator' ? operatorHints[props.node.label] : undefined,
)
</script>

<template>
  <div v-if="node" class="tree-node">
    <div
      class="tree-node-label"
      :class="[`tree-node-${node.kind}`, operatorClass]"
      :title="operatorHint"
    >
      <template v-if="node.parts">
        <span :class="node.parts.variableOnLeft ? 'tree-var' : 'tree-val'">{{
          node.parts.left
        }}</span>
        <span class="tree-cmp">{{ node.parts.op }}</span>
        <span :class="node.parts.variableOnLeft ? 'tree-val' : 'tree-var'">{{
          node.parts.right
        }}</span>
      </template>
      <template v-else>{{ node.label }}</template>
    </div>

    <ul v-if="node.children?.length" class="tree-children">
      <li v-for="(child, index) in node.children" :key="index" class="tree-child">
        <ExpressionTree :node="child" />
      </li>
    </ul>
  </div>
</template>

<style scoped>
.tree-node {
  --tree-line: #a9b8b1;
  --tree-w: 2px;
  --tree-gap: 16px;
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: center;
}

/* ---------- Узлы ---------- */
.tree-node-label {
  padding: 8px 12px;
  border: 1px solid #d5ded8;
  border-radius: 10px;
  background: #ffffff;
  color: #19231f;
  font-size: 13px;
  line-height: 1.4;
  text-align: center;
  white-space: nowrap; /* условия не переносим: длинное дерево прокручивается */
  box-shadow: 0 1px 2px rgba(25, 35, 31, 0.05);
}

.tree-node-operator {
  min-width: 56px;
  padding: 6px 16px;
  border-radius: 999px;
  font-weight: 700;
  letter-spacing: 0.04em;
  cursor: help;
}

.tree-op-and {
  border-color: #9db9d9;
  background: #e8f0fa;
  color: #245a83;
}

.tree-op-or {
  border-color: #e6c777;
  background: #fff1d1;
  color: #8b6100;
}

.tree-op-not {
  border-color: #e8aea3;
  background: #fce9e5;
  color: #a93620;
}

.tree-var {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-weight: 700;
}

.tree-cmp {
  margin: 0 6px;
  color: #697670;
  font-weight: 600;
}

.tree-val {
  padding: 1px 7px;
  border-radius: 6px;
  background: #e2f3ed;
  color: #076b5b;
  font-weight: 600;
}

/* ---------- Соединительные линии ---------- */
.tree-children {
  position: relative;
  display: flex;
  justify-content: center;
  margin: 0;
  padding: var(--tree-gap) 0 0;
  list-style: none;
}

/* Ствол от родителя */
.tree-children::before {
  content: '';
  box-sizing: border-box;
  position: absolute;
  top: 0;
  left: 50%;
  height: var(--tree-gap);
  border-left: var(--tree-w) solid var(--tree-line);
  transform: translateX(-50%);
}

.tree-child {
  position: relative;
  display: flex;
  flex: none;
  flex-direction: column;
  align-items: center;
  padding: var(--tree-gap) 8px 0;
}

/* Левая и правая половины горизонтальной перекладины + спуск к ребёнку */
.tree-child::before,
.tree-child::after {
  content: '';
  box-sizing: border-box; /* иначе рамка добавляет 2px и перекладина выступает за край */
  position: absolute;
  top: 0;
  width: 50%;
  height: var(--tree-gap);
  border-top: var(--tree-w) solid var(--tree-line);
}

.tree-child::before {
  right: 50%;
}

.tree-child::after {
  left: 50%;
  border-left: var(--tree-w) solid var(--tree-line);
}

/* Единственный ребёнок (NOT): только ствол без перекладины */
.tree-child:only-child {
  padding-top: 0;
}

.tree-child:only-child::before,
.tree-child:only-child::after {
  display: none;
}

.tree-child:first-child::before,
.tree-child:last-child::after {
  border: 0 none; /* у крайних детей нет «внешней» половины перекладины */
}

.tree-child:last-child::before {
  border-right: var(--tree-w) solid var(--tree-line);
  border-radius: 0 8px 0 0;
}

.tree-child:first-child::after {
  border-radius: 8px 0 0 0;
}

@media (max-width: 600px) {
  .tree-node-label {
    padding: 6px 8px;
    font-size: 12px;
  }

  .tree-child {
    padding-right: 4px;
    padding-left: 4px;
  }
}
</style>
