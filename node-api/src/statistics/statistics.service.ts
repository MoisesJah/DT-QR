import { BadRequestException, Injectable } from '@nestjs/common';

export interface MatrixDiagonalInfo {
  name: string;
  isDiagonal: boolean;
}

export interface StatisticsResult {
  max: number;
  min: number;
  average: number;
  sum: number;
  diagonal: MatrixDiagonalInfo[];
  anyDiagonal: boolean;
}

@Injectable()
export class StatisticsService {
  compute(matrices: Record<string, number[][]>): StatisticsResult {
    const names = Object.keys(matrices);
    if (names.length === 0) {
      throw new BadRequestException('at least one matrix is required');
    }

    let max = -Infinity;
    let min = Infinity;
    let sum = 0;
    let count = 0;
    const diagonal: MatrixDiagonalInfo[] = [];

    for (const name of names) {
      const matrix = matrices[name];
      this.validateMatrix(name, matrix);

      for (const row of matrix) {
        for (const value of row) {
          if (value > max) max = value;
          if (value < min) min = value;
          sum += value;
          count += 1;
        }
      }

      diagonal.push({ name, isDiagonal: this.isDiagonal(matrix) });
    }

    return {
      max,
      min,
      average: sum / count,
      sum,
      diagonal,
      anyDiagonal: diagonal.some((entry) => entry.isDiagonal),
    };
  }

  private validateMatrix(name: string, matrix: number[][]): void {
    if (!Array.isArray(matrix) || matrix.length === 0 || !Array.isArray(matrix[0]) || matrix[0].length === 0) {
      throw new BadRequestException(`matrix "${name}" must be a non-empty array of arrays`);
    }

    const width = matrix[0].length;
    for (const row of matrix) {
      if (!Array.isArray(row) || row.length !== width) {
        throw new BadRequestException(`matrix "${name}" rows must all have the same length`);
      }
      for (const value of row) {
        if (typeof value !== 'number' || Number.isNaN(value)) {
          throw new BadRequestException(`matrix "${name}" must only contain numbers`);
        }
      }
    }
  }

  private isDiagonal(matrix: number[][]): boolean {
    if (matrix.length !== matrix[0].length) {
      return false;
    }

    const epsilon = 1e-9;
    for (let i = 0; i < matrix.length; i++) {
      for (let j = 0; j < matrix[i].length; j++) {
        if (i !== j && Math.abs(matrix[i][j]) > epsilon) {
          return false;
        }
      }
    }
    return true;
  }
}
