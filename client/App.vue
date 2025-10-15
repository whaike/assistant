<script>
export default {
  onLaunch: function() {
    console.log('App Launch')
  },
  onShow: function() {
    console.log('App Show')
  },
  onHide: function() {
    console.log('App Hide')
  }
}
</script>

<style lang="scss">
@import '@/uni.scss';

/* 全局样式 */
page {
  background-color: $uni-bg-color-grey;
  font-size: $uni-font-size-base;
  color: $uni-text-color;
}

/* 重置样式 */
view, text, image {
  box-sizing: border-box;
}
</style>

