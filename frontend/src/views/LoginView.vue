<template>
  <Dialog :open="true">
    <DialogContent class="sm:max-w-106.25" :show-close-button="false">
      <CardHeader>
        <CardTitle>Login to your account</CardTitle>
        <CardDescription> Enter your email below to login to your account </CardDescription>
        <CardAction>
          <Button class="cursor-pointer" variant="link" @click="goToSignup"> Sign up </Button>
        </CardAction>
      </CardHeader>
      <CardContent class="p-y-20">
        <form @submit.prevent>
          <div class="grid w-full items-center gap-4">
            <div class="flex flex-col space-y-1.5">
              <Label for="email">Email</Label>
              <Input id="email" type="email" placeholder="m@example.com" v-model="email" />
            </div>
            <div class="flex flex-col space-y-1.5">
              <div class="flex items-center">
                <Label for="password">Password</Label>
              </div>
              <Input id="password" type="password" placeholder="******" v-model="password" />
            </div>
          </div>
        </form>
      </CardContent>
      <CardFooter class="flex flex-col gap-2">
        <Button class="w-full cursor-pointer" @click="onLogin"> Login </Button>
      </CardFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent } from '@/components/ui/dialog'
import {
  CardAction,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAuthStore } from '@/stores/authStore'
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const authStore = useAuthStore()
const router = useRouter()

const goToSignup = () => {
  router.push('/signup')
}

const email = ref<string>('')
const password = ref<string>('')

const onLogin = async () => {
  await authStore.login({
    email: email.value,
    password: password.value,
  })
}
</script>
