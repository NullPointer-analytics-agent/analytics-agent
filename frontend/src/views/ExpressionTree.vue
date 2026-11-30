<script setup lang="ts">
interface ExpressionTreeNode {
  kind: 'operator' | 'operand'
  label: string
  children?: ExpressionTreeNode[]
}

defineProps<{
  node: ExpressionTreeNode | null
}>()
</script>

<template>
  <div v-if="node" class="tree-node">
    <div class="tree-node-label" :class="`tree-node-${node.kind}`">
      {{ node.label }}
    </div>

    <div
      v-if="node.children?.length"
      class="tree-children"
      :class="{ 'single-child': node.children.length === 1 }"
    >
      <ExpressionTree v-for="(child, index) in node.children" :key="index" :node="child" />
    </div>
  </div>
</template>

<style scoped>
.tree-node {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 0;
}

.tree-node-label {
  padding: 9px 14px;
  border: 1px solid var(--border-color, #d5d9df);
  border-radius: 9px;
  background: var(--card-background, #fff);
  color: var(--text-color, #263238);
  font-size: 13px;
  text-align: center;
  white-space: normal;
  overflow-wrap: anywhere;
}

.tree-node-operator {
  background: #e8f0fa;
  border-color: #9db9d9;
  color: #245a83;
  font-weight: 700;
  min-width: 55px;
}

.tree-node-operand {
  font-weight: 500;
}

.tree-children {
  position: relative;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  gap: 20px;
  padding-top: 25px;
}

.tree-children::before {
  content: '';
  position: absolute;
  top: 0;
  left: 50%;
  height: 12px;
  border-left: 1px solid #aeb6c0;
}

.tree-children > .tree-node::before {
  content: '';
  position: absolute;
  top: 12px;
  height: 13px;
  border-left: 1px solid #aeb6c0;
}

.tree-children:not(.single-child)::after {
  content: '';
  position: absolute;
  top: 12px;
  left: 25%;
  right: 25%;
  border-top: 1px solid #aeb6c0;
}

.tree-children.single-child {
  padding-top: 25px;
}

@media (max-width: 600px) {
  .tree-children {
    gap: 8px;
  }

  .tree-node-label {
    padding: 7px 9px;
    font-size: 11px;
  }
}
</style>
