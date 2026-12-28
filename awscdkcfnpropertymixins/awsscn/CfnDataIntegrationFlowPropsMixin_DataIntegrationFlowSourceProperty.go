package awsscn


// The DataIntegrationFlow source parameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const dataIntegrationFlowSourceProperty: scn.CfnDataIntegrationFlowPropsMixin.DataIntegrationFlowSourceProperty = {
//     datasetSource: {
//       datasetIdentifier: 'datasetIdentifier',
//       options: {
//         dedupeRecords: false,
//         dedupeStrategy: {
//           fieldPriority: {
//             fields: [{
//               name: 'name',
//               sortOrder: 'sortOrder',
//             }],
//           },
//           type: 'type',
//         },
//         loadType: 'loadType',
//       },
//     },
//     s3Source: {
//       bucketName: 'bucketName',
//       options: {
//         fileType: 'fileType',
//       },
//       prefix: 'prefix',
//     },
//     sourceName: 'sourceName',
//     sourceType: 'sourceType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowsource.html
//
type CfnDataIntegrationFlowPropsMixin_DataIntegrationFlowSourceProperty struct {
	// The dataset source configuration parameters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowsource.html#cfn-scn-dataintegrationflow-dataintegrationflowsource-datasetsource
	//
	DatasetSource interface{} `field:"optional" json:"datasetSource" yaml:"datasetSource"`
	// The S3 source configuration parameters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowsource.html#cfn-scn-dataintegrationflow-dataintegrationflowsource-s3source
	//
	S3Source interface{} `field:"optional" json:"s3Source" yaml:"s3Source"`
	// The source name that can be used as table alias in SQL transformation query.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowsource.html#cfn-scn-dataintegrationflow-dataintegrationflowsource-sourcename
	//
	SourceName *string `field:"optional" json:"sourceName" yaml:"sourceName"`
	// The source type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-scn-dataintegrationflow-dataintegrationflowsource.html#cfn-scn-dataintegrationflow-dataintegrationflowsource-sourcetype
	//
	SourceType *string `field:"optional" json:"sourceType" yaml:"sourceType"`
}

