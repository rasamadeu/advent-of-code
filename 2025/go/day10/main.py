import numpy as np
import numpy.typing as npt
from scipy.linalg import lu


class Procedure:
    def __init__(self, buttons: npt.ArrayLike, joltage: npt.ArrayLike):
        self.buttons: npt.ArrayLike = buttons
        self.joltage: npt.ArrayLike = joltage

    def solve_buttons(self) -> npt.NDArray:
        return np.linalg.lstsq(self.buttons, self.joltage)[0]

    def rank(self) -> int:
        return np.linalg.matrix_rank(self.buttons)

    def __repr__(self) -> str:
        l, u = lu(self.buttons, permute_l=True)
        return (
            f"Buttons:\n{self.buttons}\nJoltage:\n{self.joltage}\n"
            + f"L:\n{l}\nU:\n{u}"
        )


def parse_numbers(input: str) -> list[int]:
    return [int(num) for num in input[1:-1].split(",")]


def get_procedures(filename: str) -> list[Procedure]:
    with open(filename, "r") as f:
        lines = [line[:-1] for line in f.readlines()]
    procedures: list[Procedure] = []
    for line in lines:
        fields = line.split(" ")
        joltage = np.array(parse_numbers(fields[-1]))
        button_list = [parse_numbers(btn) for btn in fields[1:-1]]
        buttons = np.zeros((len(joltage), len(button_list)), dtype=int)
        for i, button in enumerate(button_list):
            for _, k in enumerate(button):
                buttons[k, i] = 1
        procedures.append(Procedure(buttons, joltage))
    return procedures


def main():
    procedures = get_procedures("./test_input.dat")
    for procedure in procedures:
        print(procedure)
        print(procedure.rank())
        print(procedure.solve_buttons())


if __name__ == "__main__":
    main()
