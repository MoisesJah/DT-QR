import { BadRequestException } from '@nestjs/common';
import { StatisticsService } from './statistics.service';

describe('StatisticsService', () => {
  let service: StatisticsService;

  beforeEach(() => {
    service = new StatisticsService();
  });

  it('computes max, min, average and sum across all matrices', () => {
    const result = service.compute({
      q: [
        [1, 2],
        [3, 4],
      ],
      r: [
        [5, 6],
        [7, 8],
      ],
    });

    expect(result.max).toBe(8);
    expect(result.min).toBe(1);
    expect(result.sum).toBe(36);
    expect(result.average).toBe(4.5);
  });

  it('detects a diagonal matrix', () => {
    const result = service.compute({
      identity: [
        [1, 0],
        [0, 1],
      ],
      dense: [
        [1, 2],
        [3, 4],
      ],
    });

    expect(result.diagonal).toEqual([
      { name: 'identity', isDiagonal: true },
      { name: 'dense', isDiagonal: false },
    ]);
    expect(result.anyDiagonal).toBe(true);
  });

  it('reports anyDiagonal as false when no matrix is diagonal', () => {
    const result = service.compute({
      a: [
        [1, 2],
        [3, 4],
      ],
    });

    expect(result.anyDiagonal).toBe(false);
  });

  it('rejects an empty matrices object', () => {
    expect(() => service.compute({})).toThrow(BadRequestException);
  });

  it('rejects jagged rows', () => {
    expect(() =>
      service.compute({
        a: [[1, 2], [3]],
      }),
    ).toThrow(BadRequestException);
  });

  it('treats a non-square matrix as not diagonal', () => {
    const result = service.compute({
      a: [
        [1, 0, 0],
        [0, 1, 0],
      ],
    });

    expect(result.diagonal[0].isDiagonal).toBe(false);
  });
});
