<template>
  <div class="min-h-screen flex flex-col justify-between gap-6 p-6">
    <!-- posts -->
    <div>
      <div v-if="!myPostsStore.paginatedPosts.length" class="text-gray-500">No posts yet</div>
      <div v-else class="grid gap-6 grid-cols-1 sm:grid-cols-2 md:grid-cols-3">
        <PostCard
          v-for="post in myPostsStore.paginatedPosts"
          :key="post.id"
          :post="post"
        ></PostCard>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="myPostsStore.total > myPostsStore.limit" class="mt-auto">
      <Pagination
        :items-per-page="myPostsStore.limit"
        :total="myPostsStore.total"
        :default-page="myPostsStore.page"
      >
        <PaginationContent v-slot="{ items }">
          <PaginationPrevious
            :disabled="!myPostsStore.hasPrevPage"
            @click="changePage(myPostsStore.page - 1)"
          ></PaginationPrevious>

          <template v-for="(item, index) in items" :key="index">
            <PaginationItem
              v-if="item.type === 'page'"
              :value="item.value"
              :is-active="item.value === myPostsStore.page"
              @click="changePage(item.value)"
            >
              {{ item.value }}
            </PaginationItem>
          </template>

          <PaginationEllipsis :index="4"></PaginationEllipsis>

          <PaginationNext
            :disabled="!myPostsStore.hasNextPage"
            @click="changePage(myPostsStore.page + 1)"
          ></PaginationNext>
        </PaginationContent>
      </Pagination>
    </div>
  </div>
</template>

<script setup lang="ts">
import PostCard from '@/components/PostCard.vue'
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination'
import { useMyPostsStore } from '@/stores/myPostsStore'

const myPostsStore = useMyPostsStore()

const changePage = (newPage: number) => {
  if (newPage < 1) return
  myPostsStore.fetchPosts(newPage)
}
</script>
