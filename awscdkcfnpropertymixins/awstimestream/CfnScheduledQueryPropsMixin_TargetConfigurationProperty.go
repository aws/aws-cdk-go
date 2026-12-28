package awstimestream


// Configuration used for writing the output of a query.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   const targetConfigurationProperty: timestream.CfnScheduledQueryPropsMixin.TargetConfigurationProperty = {
//     timestreamConfiguration: {
//       databaseName: 'databaseName',
//       dimensionMappings: [{
//         dimensionValueType: 'dimensionValueType',
//         name: 'name',
//       }],
//       measureNameColumn: 'measureNameColumn',
//       mixedMeasureMappings: [{
//         measureName: 'measureName',
//         measureValueType: 'measureValueType',
//         multiMeasureAttributeMappings: [{
//           measureValueType: 'measureValueType',
//           sourceColumn: 'sourceColumn',
//           targetMultiMeasureAttributeName: 'targetMultiMeasureAttributeName',
//         }],
//         sourceColumn: 'sourceColumn',
//         targetMeasureName: 'targetMeasureName',
//       }],
//       multiMeasureMappings: {
//         multiMeasureAttributeMappings: [{
//           measureValueType: 'measureValueType',
//           sourceColumn: 'sourceColumn',
//           targetMultiMeasureAttributeName: 'targetMultiMeasureAttributeName',
//         }],
//         targetMultiMeasureName: 'targetMultiMeasureName',
//       },
//       tableName: 'tableName',
//       timeColumn: 'timeColumn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-targetconfiguration.html
//
type CfnScheduledQueryPropsMixin_TargetConfigurationProperty struct {
	// Configuration needed to write data into the Timestream database and table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-timestream-scheduledquery-targetconfiguration.html#cfn-timestream-scheduledquery-targetconfiguration-timestreamconfiguration
	//
	TimestreamConfiguration interface{} `field:"optional" json:"timestreamConfiguration" yaml:"timestreamConfiguration"`
}

