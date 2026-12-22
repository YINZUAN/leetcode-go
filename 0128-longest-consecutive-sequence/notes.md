先将全部数字存进哈希表
再从没有前驱（num-1）开始遍历
技巧：用bool充当value可以简化代码，如：if ! numSet[num-1]