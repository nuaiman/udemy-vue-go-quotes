<template>
  <Dialog :open="true">
    <DialogContent class="sm:max-w-106.25" :show-close-button="false">
      <CardHeader>
        <CardTitle>Create Quote</CardTitle>
      </CardHeader>
      <CardContent class="p-y-20">
        <form @submit.prevent>
          <div class="grid w-full items-center gap-4">
            <div class="flex flex-col space-y-1.5">
              <Label for="title">Title</Label>
              <Input id="title" type="text" v-model="title" />
            </div>
            <div class="flex flex-col space-y-1.5">
              <div class="flex flex-col space-y-1.5">
                <Label for="body">Body</Label>
                <Input id="body" type="text" v-model="body" />
              </div>
            </div>
          </div>
        </form>
      </CardContent>
      <CardFooter class="flex flex-col gap-2">
        <Button class="w-full cursor-pointer" @click="onAddPost"> Add </Button>
      </CardFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { ref } from 'vue'
import { useMyPostsStore } from '@/stores/myPostsStore'

const myPostsStore = useMyPostsStore()

const title = ref<string>('')
const body = ref<string>('')

const onAddPost = async () => {
  await myPostsStore.createPost({ title: title.value, body: body.value })
}
</script>
