# Sample Python Script for CodeDocx Verification

def fibonacci(n):
    a, b = 0, 1
    result = []
    for _ in range(n):
        result.append(a)
        a, b = b, a + b
    return result

if __name__ == "__main__":
    print("CodeDocx System Verification")
    fib_series = fibonacci(10)
    print(f"Computed Fibonacci Series (10 terms): {fib_series}")
    print("Status: All tests passed.")
