
fun String.countVowels(): Int {
    var count = 0

    for (ch in lowercase()) {
        if (ch in "aeiou") {
            count++
        }
    }

    return count
}


fun Int.isEven(): Boolean {
    return this % 2 == 0
}


fun safeLength(text: String?): Int {
    return text?.length ?: 0
}

fun main() {
    println("Vowels in Kotlin Programming: " +
            "Kotlin Programming".countVowels())

    println("10 is even: " + 10.isEven())
    println("7 is even: " + 7.isEven())

    println("Hello length: " + safeLength("Hello"))
    println("Null length: " + safeLength(null))
}
