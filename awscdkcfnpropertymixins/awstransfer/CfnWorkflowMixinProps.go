package awstransfer

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnWorkflowPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transfer as transfer } from '@aws-cdk/cfn-property-mixins';
//
//   declare const copyStepDetails: any;
//   declare const customStepDetails: any;
//   declare const deleteStepDetails: any;
//   declare const tagStepDetails: any;
//   const cfnWorkflowMixinProps: transfer.CfnWorkflowMixinProps = {
//     description: 'description',
//     onExceptionSteps: [{
//       copyStepDetails: copyStepDetails,
//       customStepDetails: customStepDetails,
//       decryptStepDetails: {
//         destinationFileLocation: {
//           efsFileLocation: {
//             fileSystemId: 'fileSystemId',
//             path: 'path',
//           },
//           s3FileLocation: {
//             bucket: 'bucket',
//             key: 'key',
//           },
//         },
//         name: 'name',
//         overwriteExisting: 'overwriteExisting',
//         sourceFileLocation: 'sourceFileLocation',
//         type: 'type',
//       },
//       deleteStepDetails: deleteStepDetails,
//       tagStepDetails: tagStepDetails,
//       type: 'type',
//     }],
//     steps: [{
//       copyStepDetails: copyStepDetails,
//       customStepDetails: customStepDetails,
//       decryptStepDetails: {
//         destinationFileLocation: {
//           efsFileLocation: {
//             fileSystemId: 'fileSystemId',
//             path: 'path',
//           },
//           s3FileLocation: {
//             bucket: 'bucket',
//             key: 'key',
//           },
//         },
//         name: 'name',
//         overwriteExisting: 'overwriteExisting',
//         sourceFileLocation: 'sourceFileLocation',
//         type: 'type',
//       },
//       deleteStepDetails: deleteStepDetails,
//       tagStepDetails: tagStepDetails,
//       type: 'type',
//     }],
//     structuredLogDestinations: ['structuredLogDestinations'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transfer-workflow.html
//
type CfnWorkflowMixinProps struct {
	// Specifies the text description for the workflow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transfer-workflow.html#cfn-transfer-workflow-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Specifies the steps (actions) to take if errors are encountered during execution of the workflow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transfer-workflow.html#cfn-transfer-workflow-onexceptionsteps
	//
	OnExceptionSteps interface{} `field:"optional" json:"onExceptionSteps" yaml:"onExceptionSteps"`
	// Specifies the details for the steps that are in the specified workflow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transfer-workflow.html#cfn-transfer-workflow-steps
	//
	Steps interface{} `field:"optional" json:"steps" yaml:"steps"`
	// Specifies the log destinations for the workflow.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transfer-workflow.html#cfn-transfer-workflow-structuredlogdestinations
	//
	StructuredLogDestinations *[]*string `field:"optional" json:"structuredLogDestinations" yaml:"structuredLogDestinations"`
	// Key-value pairs that can be used to group and search for workflows.
	//
	// Tags are metadata attached to workflows for any purpose.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-transfer-workflow.html#cfn-transfer-workflow-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

