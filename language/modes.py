# The language suite's file modes case in Python: the mode of the file f, 1,000 times.
import os

for i in range(1000):
    m = os.stat("f").st_mode & 0o7777
print(oct(m)[2:])
