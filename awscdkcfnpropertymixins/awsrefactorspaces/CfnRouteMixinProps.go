package awsrefactorspaces

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnRoutePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_refactorspaces as refactorspaces } from '@aws-cdk/cfn-property-mixins';
//   const cfnRouteMixinProps: refactorspaces.CfnRouteMixinProps = {
//     applicationIdentifier: 'applicationIdentifier',
//     defaultRoute: {
//       activationState: 'activationState',
//     },
//     environmentIdentifier: 'environmentIdentifier',
//     routeType: 'routeType',
//     serviceIdentifier: 'serviceIdentifier',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     uriPathRoute: {
//       activationState: 'activationState',
//       appendSourcePath: false,
//       includeChildPaths: false,
//       methods: ['methods'],
//       sourcePath: 'sourcePath',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html
//
type CfnRouteMixinProps struct {
	// The unique identifier of the application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html#cfn-refactorspaces-route-applicationidentifier
	//
	ApplicationIdentifier interface{} `field:"optional" json:"applicationIdentifier" yaml:"applicationIdentifier"`
	// Configuration for the default route type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html#cfn-refactorspaces-route-defaultroute
	//
	DefaultRoute interface{} `field:"optional" json:"defaultRoute" yaml:"defaultRoute"`
	// The unique identifier of the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html#cfn-refactorspaces-route-environmentidentifier
	//
	EnvironmentIdentifier interface{} `field:"optional" json:"environmentIdentifier" yaml:"environmentIdentifier"`
	// The route type of the route.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html#cfn-refactorspaces-route-routetype
	//
	RouteType *string `field:"optional" json:"routeType" yaml:"routeType"`
	// The unique identifier of the service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html#cfn-refactorspaces-route-serviceidentifier
	//
	ServiceIdentifier interface{} `field:"optional" json:"serviceIdentifier" yaml:"serviceIdentifier"`
	// The tags assigned to the route.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html#cfn-refactorspaces-route-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The configuration for the URI path route type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-refactorspaces-route.html#cfn-refactorspaces-route-uripathroute
	//
	UriPathRoute interface{} `field:"optional" json:"uriPathRoute" yaml:"uriPathRoute"`
}

