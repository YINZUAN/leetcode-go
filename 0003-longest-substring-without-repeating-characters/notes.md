想象右手往右探索，遇到出现过的左手就往右缩
构建哈希make(map[byte]int) -> 也可以写成var window [128]int 题目说明字符串只包含英文字母、数字、符号和空格，这些都属于标准 ASCII 字符，在 Go 里，c := s[right] 拿到的 byte 本质上就是一个数字，所以 window['a'] 就等价于 window[97]，可以直接拿来当数组下标用。
缩窗口用for不用if，原因：if只能删掉一个
只要int大于1，就一直删
长度right-left+1