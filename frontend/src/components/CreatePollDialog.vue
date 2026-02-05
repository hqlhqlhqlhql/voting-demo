<script setup lang="ts">
import { ref, watch } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { pollsApi } from '../api'
import type { FormInstanceFunctions } from 'tdesign-vue-next'

interface Props {
  visible: boolean
}

interface Emits {
  (e: 'update:visible', value: boolean): void
  (e: 'success'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const formRef = ref<FormInstanceFunctions>()
const createLoading = ref(false)
const createForm = ref({
  title: '',
  options: ['', ''],
  show_result: true,
  max_choices: 1
})

const createRules = {
  title: [
    { required: true, message: '请输入投票标题' },
    { min: 2, message: '标题至少 2 个字符', type: 'warning' },
    { max: 100, message: '标题最多 100 个字符', type: 'warning' }
  ]
}

// 监听 visible 变化，打开时重置表单
watch(() => props.visible, (newVal) => {
  if (newVal) {
    createForm.value = {
      title: '',
      options: ['', ''],
      show_result: true,
      max_choices: 1
    }
  }
})

function addOption() {
  if (createForm.value.options.length >= 10) {
    MessagePlugin.warning('最多支持 10 个选项')
    return
  }
  createForm.value.options.push('')
}

function removeOption(index: number) {
  if (createForm.value.options.length <= 2) {
    MessagePlugin.warning('至少需要 2 个选项')
    return
  }
  createForm.value.options.splice(index, 1)
}

async function handleCreatePoll() {
  // 手动验证表单
  const valid = await formRef.value?.validate()
  if (valid !== true) {
    // 验证失败
    return
  }

  const validOptions = createForm.value.options.filter(opt => opt.trim())
  if (validOptions.length < 2) {
    MessagePlugin.warning('至少需要 2 个有效选项')
    return
  }

  createLoading.value = true
  try {
    const res = await pollsApi.createPoll({
      title: createForm.value.title,
      options: validOptions,
      show_result: createForm.value.show_result,
      max_choices: createForm.value.max_choices
    })

    if (res.data.code === 0) {
      MessagePlugin.success('创建成功')
      emit('update:visible', false)
      emit('success')
    }
  } catch (error: any) {
    const message = error.response?.data?.message || '创建失败'
    MessagePlugin.error(message)
  } finally {
    createLoading.value = false
  }
}
</script>

<template>
  <t-dialog
    :visible="visible"
    @update:visible="emit('update:visible', $event)"
    header="创建新投票"
    width="600px"
    :confirm-btn="{
      content: '创建',
      theme: 'primary',
      loading: createLoading
    }"
    :on-confirm="handleCreatePoll"
  >
    <t-form ref="formRef" :data="createForm" :rules="createRules" colon>
      <t-form-item label="投票标题" name="title">
        <t-input
          v-model="createForm.title"
          placeholder="请输入投票标题"
          :clearable="true"
          maxlength="100"
        />
      </t-form-item>

      <t-form-item label="最多可选">
        <t-input-number
          v-model="createForm.max_choices"
          :min="1"
          :max="10"
          placeholder="默认为1（单选）"
        />
        <span class="form-tip">设置为1表示单选，大于1表示多选</span>
      </t-form-item>

      <t-form-item label="投票选项">
        <div class="options-list">
          <div v-for="(option, index) in createForm.options" :key="index" class="option-input">
            <t-input
              v-model="createForm.options[index]"
              :placeholder="`选项 ${index + 1}`"
              :clearable="true"
              maxlength="100"
            />
            <t-button
              variant="dashed"
              size="small"
              :disabled="createForm.options.length <= 2"
              @click="removeOption(index)"
            >
              删除
            </t-button>
          </div>
          <t-button
            variant="dashed"
            block
            :disabled="createForm.options.length >= 10"
            @click="addOption"
          >
            + 添加选项
          </t-button>
        </div>
      </t-form-item>

      <t-form-item label="结果显示">
        <t-switch v-model="createForm.show_result" />
        <span class="form-tip">开启后，所有人都能看到投票结果</span>
      </t-form-item>
    </t-form>
  </t-dialog>
</template>

<style scoped>
.options-list {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.option-input {
  display: flex;
  gap: 0.5rem;
}

.option-input .t-input {
  flex: 1;
}

.form-tip {
  margin-left: 0.75rem;
  font-size: 0.85rem;
  color: #999;
}
</style>
