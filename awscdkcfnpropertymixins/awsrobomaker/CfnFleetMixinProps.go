package awsrobomaker


// Properties for CfnFleetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_robomaker as robomaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnFleetMixinProps: robomaker.CfnFleetMixinProps = {
//     name: 'name',
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-fleet.html
//
type CfnFleetMixinProps struct {
	// The name of the fleet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-fleet.html#cfn-robomaker-fleet-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The list of all tags added to the fleet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-robomaker-fleet.html#cfn-robomaker-fleet-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

