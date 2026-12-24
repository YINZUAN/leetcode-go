先排序，然后固定一个数，剩下两个用双指针，向中间收缩
sum小了left++，sum大了right--
内层要用for left < right包起来
注意要对i，left，right去重，left和right去重后还要分别++，--
注意如果第一个数已经大于零直接break