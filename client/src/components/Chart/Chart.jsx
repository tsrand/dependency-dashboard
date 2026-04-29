import React from 'react';
import { Column } from '@ant-design/plots';
import { Card } from 'antd';

const BarChart = ({ data }) => {
  const chartData = data?.map(item => ({
    ...item,
    displayName: `${item.Name}\n(${item.Version})`,
  })) || [];

  const config = {
    data: chartData,
    xField: 'displayName',
    yField: 'Score',

    sort: {
      reverse: true,
      by: 'y',
    },

    style: {
      fill: (d) => {
        if (d.OpenSSFScore >= 7) return '#52c41a';
        if (d.OpenSSFScore >= 4) return '#faad14';
        return '#ff4d4f';
      },
      maxWidth: 50,
      radiusTopLeft: 4,
      radiusTopRight: 4,
    },

    axis: {
      y: {
        title: 'OpenSSF Score',
        min: 0,
        max: 10,
      },
      x: {
        title: 'Dependency Name',
        labelAutoRotate: true,
      }
    },

    tooltip: {
      title: 'Name',
      items: [{ channel: 'y', name: 'Score', valueFormatter: (v) => v.toFixed(2) }],
    },
  };

  return (
    <Card
      title="Bar Chart"
      variant="outlined"
      style={{ marginBottom: '24px' }}
    >
      <div style={{ height: '300px' }}>
        <Column {...config} />
      </div>
    </Card>
  );
};

export default BarChart;
