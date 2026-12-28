package awsworkspacesweb

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnUserAccessLoggingSettingsPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const cfnUserAccessLoggingSettingsMixinProps: workspacesweb.CfnUserAccessLoggingSettingsMixinProps = {
//     kinesisStreamArn: 'kinesisStreamArn',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-useraccessloggingsettings.html
//
type CfnUserAccessLoggingSettingsMixinProps struct {
	// The ARN of the Kinesis stream.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-useraccessloggingsettings.html#cfn-workspacesweb-useraccessloggingsettings-kinesisstreamarn
	//
	KinesisStreamArn *string `field:"optional" json:"kinesisStreamArn" yaml:"kinesisStreamArn"`
	// The tags to add to the user access logging settings resource.
	//
	// A tag is a key-value pair.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspacesweb-useraccessloggingsettings.html#cfn-workspacesweb-useraccessloggingsettings-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

