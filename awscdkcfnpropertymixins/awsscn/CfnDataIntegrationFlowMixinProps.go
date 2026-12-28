package awsscn

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnDataIntegrationFlowPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_scn as scn } from '@aws-cdk/cfn-property-mixins';
//   const cfnDataIntegrationFlowMixinProps: scn.CfnDataIntegrationFlowMixinProps = {
//     instanceId: 'instanceId',
//     name: 'name',
//     sources: [{
//       datasetSource: {
//         datasetIdentifier: 'datasetIdentifier',
//         options: {
//           dedupeRecords: false,
//           dedupeStrategy: {
//             fieldPriority: {
//               fields: [{
//                 name: 'name',
//                 sortOrder: 'sortOrder',
//               }],
//             },
//             type: 'type',
//           },
//           loadType: 'loadType',
//         },
//       },
//       s3Source: {
//         bucketName: 'bucketName',
//         options: {
//           fileType: 'fileType',
//         },
//         prefix: 'prefix',
//       },
//       sourceName: 'sourceName',
//       sourceType: 'sourceType',
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     target: {
//       datasetTarget: {
//         datasetIdentifier: 'datasetIdentifier',
//         options: {
//           dedupeRecords: false,
//           dedupeStrategy: {
//             fieldPriority: {
//               fields: [{
//                 name: 'name',
//                 sortOrder: 'sortOrder',
//               }],
//             },
//             type: 'type',
//           },
//           loadType: 'loadType',
//         },
//       },
//       targetType: 'targetType',
//     },
//     transformation: {
//       sqlTransformation: {
//         query: 'query',
//       },
//       transformationType: 'transformationType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scn-dataintegrationflow.html
//
type CfnDataIntegrationFlowMixinProps struct {
	// The Amazon Web Services Supply Chain instance identifier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scn-dataintegrationflow.html#cfn-scn-dataintegrationflow-instanceid
	//
	InstanceId *string `field:"optional" json:"instanceId" yaml:"instanceId"`
	// The name of the DataIntegrationFlow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scn-dataintegrationflow.html#cfn-scn-dataintegrationflow-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The source configurations for the DataIntegrationFlow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scn-dataintegrationflow.html#cfn-scn-dataintegrationflow-sources
	//
	Sources interface{} `field:"optional" json:"sources" yaml:"sources"`
	// The tags for the DataIntegrationFlow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scn-dataintegrationflow.html#cfn-scn-dataintegrationflow-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The DataIntegrationFlow target parameters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scn-dataintegrationflow.html#cfn-scn-dataintegrationflow-target
	//
	Target interface{} `field:"optional" json:"target" yaml:"target"`
	// The DataIntegrationFlow transformation parameters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-scn-dataintegrationflow.html#cfn-scn-dataintegrationflow-transformation
	//
	Transformation interface{} `field:"optional" json:"transformation" yaml:"transformation"`
}

